package web

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/hellwand/tasmofleet/internal/auth"
	"github.com/hellwand/tasmofleet/internal/config"
	"github.com/hellwand/tasmofleet/internal/store"
	"github.com/hellwand/tasmofleet/internal/sysconfig"
	"github.com/hellwand/tasmofleet/internal/web/ui"
)

// formBody is the HTML of the settings form (between its opening tag and its closing tag).
func formBody(t *testing.T, page string) string {
	t.Helper()
	i := strings.Index(page, `<form id="sysform"`)
	j := strings.Index(page[max(i, 0):], "</form>")
	if i < 0 || j < 0 {
		t.Fatal("no settings form on the page")
	}
	return page[i : i+j]
}

// fieldHTML is the markup of one setting's wrapper (up to the next wrapper), so a test can ask
// what sits inside it.
func fieldHTML(t *testing.T, page, key string) string {
	t.Helper()
	marker := `data-key="` + key + `"`
	i := strings.Index(page, marker)
	if i < 0 {
		t.Fatalf("no field wrapper for %s", key)
	}
	rest := page[i+len(marker):]
	if j := strings.Index(rest, `data-key="`); j >= 0 {
		rest = rest[:j]
	}
	return rest
}

// Why (#1113): six tabs that each name one topic. Discovery joined Network (finding devices needs the
// device networks), and the firmware settings joined Advanced, so no two tabs overlap. The Backups and
// Snapshots entries stay in the list (they are pages of their own: sysAdvanced indexes it). A field that no
// tab names must still land somewhere, never vanish.
func TestSystemSettingsHasTheApprovedTabs(t *testing.T) {
	// backups is the Devices -> Backups page and snapshots the System -> TasmoFleet backup page (#409, #410), kept
	// off the Settings page's tab row
	want := []string{"general", "network", "mqtt", "backups", "notifications", "signin", "advanced", "snapshots"}
	if len(sysLayout) != len(want) {
		t.Fatalf("%d layout entries, want %d", len(sysLayout), len(want))
	}
	for i, d := range sysLayout {
		if d.Slug != want[i] {
			t.Errorf("tab %d is %s, want %s", i, d.Slug, want[i])
		}
	}
	if tab, _ := sysPlace("SOMETHING_NEW"); sysLayout[tab].Slug != "advanced" {
		t.Error("a field without a place must land on Advanced, not vanish")
	}
	// The tab row the person sees: six tabs, in this order, with these names.
	e, _, _, _ := sysEnv(t, true)
	_, page := e.do(t, "GET", "/settings/system", "admin", nil)
	i := strings.Index(page, `<nav class="utabs" aria-label="Settings sections">`)
	if i < 0 {
		t.Fatal("no Settings sections nav")
	}
	nav := page[i : i+strings.Index(page[i:], "</nav>")]
	var got []string
	for _, m := range regexp.MustCompile(`<a class="utab" href="/tf/settings/system\?tab=([a-z]+)"[^>]*>([^<]*)</a>`).FindAllStringSubmatch(nav, -1) {
		got = append(got, m[1]+"="+m[2])
	}
	wantTabs := []string{"general=General", "network=Network &amp; discovery", "mqtt=MQTT", "notifications=Notifications", "signin=Sign-in", "advanced=Advanced"}
	if !slices.Equal(got, wantTabs) {
		t.Errorf("tab row %v, want %v", got, wantTabs)
	}
	// The old tab names are gone and not redirected (no compatibility shims before 1.0):
	// an unknown tab shows the first one.
	for _, old := range []string{"fwsource", "discovery", "firmware"} {
		_, body := e.do(t, "GET", "/settings/system?tab="+old, "admin", nil)
		if !strings.Contains(body, `<a class="utab" href="/tf/settings/system?tab=general" aria-current="page">General</a>`) {
			t.Errorf("the old tab name %s must open the first tab", old)
		}
	}
	// The Snapshots page is no tab of the Settings page, not even by address.
	_, body := e.do(t, "GET", "/settings/system?tab=snapshots", "admin", nil)
	if strings.Contains(body, `data-sys-tab="snapshots"`) || !strings.Contains(body, `<a class="utab" href="/tf/settings/system?tab=general" aria-current="page">General</a>`) {
		t.Error("?tab=snapshots must open the Settings page's first tab")
	}
}

// sysPanel is the markup of one tab's panel on the Settings page (up to the next panel).
func sysPanel(t *testing.T, page, slug string) string {
	t.Helper()
	i := strings.Index(page, `data-sys-tab="`+slug+`"`)
	if i < 0 {
		t.Fatalf("no %s panel", slug)
	}
	rest := page[i+10:]
	if j := strings.Index(rest, `data-sys-tab="`); j >= 0 {
		rest = rest[:j]
	}
	return rest
}

// Why (#335, #1113): both ways of finding new devices sit with the device networks they are limited to, on one
// tab, and the MQTT tab is only the connection. The old addresses ?tab=scan and ?tab=discovery are not
// redirected (no shims): they open the first tab.
func TestSystemSettingsNetworkTabHoldsTheNetworksAndBothWaysOfFindingDevices(t *testing.T) {
	e, _, _, _ := sysEnv(t, true)
	_, page := e.do(t, "GET", "/settings/system", "admin", nil)
	mqtt, network := sysPanel(t, page, "mqtt"), sysPanel(t, page, "network")
	for _, id := range []string{`id="card-broker"`, `id="card-topics"`} {
		if !strings.Contains(mqtt, id) {
			t.Errorf("the MQTT tab lost %s", id)
		}
	}
	if strings.Contains(mqtt, "MQTT discovery") || strings.Contains(mqtt, "DISCOVERY_MQTT") {
		t.Error("MQTT discovery must have left the MQTT tab")
	}
	for _, want := range []string{`id="card-networks"`, `id="card-health"`, `id="card-credentials"`, `id="card-mqttdiscovery"`, `name="v.DISCOVERY_MQTT"`, `id="card-scan"`, `name="v.DISCOVERY_SCAN"`} {
		if !strings.Contains(network, want) {
			t.Errorf("the Network & discovery tab lacks %s", want)
		}
	}
	if strings.Index(network, `id="card-mqttdiscovery"`) > strings.Index(network, `id="card-scan"`) {
		t.Error("MQTT discovery comes first, the network scan below it")
	}
	if !strings.Contains(network, `href="/tf/settings/system?tab=network#card-networks"`) {
		t.Error("the network scan card must link to the device networks it is limited to")
	}
	if strings.Contains(network, "(Network &amp; devices)") {
		t.Error("the scan card names a tab that is gone")
	}
	_, body := e.do(t, "GET", "/settings/system?tab=scan", "admin", nil)
	if !strings.Contains(body, `<a class="utab" href="/tf/settings/system?tab=general" aria-current="page">General</a>`) {
		t.Error("the old tab=scan must open the first tab, not redirect")
	}
	_, body = e.do(t, "GET", "/settings/system?tab=network", "admin", nil)
	if !strings.Contains(body, `href="/tf/settings/system?tab=network" aria-current="page">Network &amp; discovery</a>`) {
		t.Error("?tab=network opens the Network & discovery tab")
	}
}

// Why (#1113): the firmware settings are set once and rarely touched, so they sit on Advanced instead of a tab
// of their own, with their card titles kept; the container list and Reset still follow the form there.
func TestSystemSettingsFirmwareSitsOnAdvanced(t *testing.T) {
	e, _, _, _ := sysEnv(t, true)
	_, page := e.do(t, "GET", "/settings/system?tab=advanced", "admin", nil)
	advanced := sysPanel(t, page, "advanced")
	for _, want := range []string{`id="card-source"`, `name="v.FIRMWARE_BASE_URL"`, `id="card-crosscheck"`, `id="card-ota"`, `name="v.OTA_PARALLEL"`,
		"Firmware source", "Cross-check", "Updates (OTA)"} {
		if !strings.Contains(advanced, want) {
			t.Errorf("the Advanced tab lacks %s", want)
		}
	}
	if !strings.Contains(page, `id="after-advanced" data-sys-tab="advanced">`) {
		t.Error("the container list and Reset must follow the form on Advanced")
	}
}

// Why (#333): the option only matters while the host or port is being changed, so it belongs to
// the Host/Port row, not to the password. Without script it stays visible there; sysform.js
// shows it only when host or port differs from the stored value.
func TestSystemSettingsKeepPasswordOptionSitsUnderTheBrokerRow(t *testing.T) {
	e, _, _, _ := sysEnv(t, true)
	_, page := e.do(t, "GET", "/settings/system?tab=mqtt", "admin", nil)
	const word = "Broker changed: keep the stored password for the new broker"
	if strings.Count(page, word) != 1 || strings.Contains(page, "Keep the stored password if the broker changes") {
		t.Fatalf("want the new wording exactly once, old wording gone")
	}
	opt := strings.Index(page, `name="reuse.MQTT_PASSWORD"`)
	port, pw := strings.Index(page, `name="mqtt.port"`), strings.Index(page, `name="v.MQTT_PASSWORD"`)
	if opt < 0 || port >= opt || opt >= pw {
		t.Errorf("option at %d must sit after the port (%d) and before the password field (%d)", opt, port, pw)
	}
	if !strings.Contains(page, `data-broker-keep`) {
		t.Error("the option needs its script hook")
	}
}

// Why (#334): a field that depends on a switch follows it as a normal field of the card; the
// indented block with a rule on the left is gone. Dimming stays (data-depends).
func TestSettingsDependentFieldsHaveNoIndentedBlock(t *testing.T) {
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?s)\n\.dep \{(.*?)\}`).FindSubmatch(css)
	if m == nil {
		t.Fatal("no .dep rule")
	}
	for _, bad := range []string{"border-left", "margin-left", "padding-left"} {
		if strings.Contains(string(m[1]), bad) {
			t.Errorf(".dep must not have %s: no indented block under a switch", bad)
		}
	}
}

// Why: the staggered grid came from "Reset ... on save" being its own grid cell next to the field.
// The reset control now belongs to the field that owns it, so no field can push another around.
func TestSystemSettingsResetControlIsInsideItsOwnField(t *testing.T) {
	e, _, _, _ := sysEnvFull(t, true, func(d *Deps) { d.BackupFleet = &fakeFleet{} })
	// a stored BACKUP_KEEP (the fixture stores MQTT_URL and MQTT_PASSWORD) must offer a reset too
	e.do(t, "POST", "/devices/backups", "admin", url.Values{"csrf": {"tok"}, "v.BACKUP_KEEP": {"4"}})
	_, page := e.do(t, "GET", "/settings/system", "admin", nil)
	_, bk := e.do(t, "GET", "/devices/backups", "admin", nil)
	page += bk
	for _, key := range []string{"BACKUP_KEEP", "MQTT_URL", "MQTT_PASSWORD"} {
		in := fieldHTML(t, page, key)
		if !strings.Contains(in, `name="clear.`+key+`"`) {
			t.Errorf("%s is stored, so its own wrapper must hold the reset control", key)
		}
	}
	if strings.Contains(page, `class="ucheck sys-reset"`) {
		t.Error("a reset checkbox is still a grid cell of its own")
	}
	if strings.Contains(page, "to the default on save") {
		t.Error("the old two-line reset wording is still there")
	}
}

// Why: help text was most of every tab. A field's help is one short line; anything longer is
// behind the info button. "Applies after a restart." nine times is replaced by one badge.
func TestSystemSettingsHelpIsOneShortLine(t *testing.T) {
	for _, st := range sysconfig.Fields() {
		ui := sysFieldCopy(st.Key)
		if len(ui.Help) > 72 {
			t.Errorf("%s: help is %d characters (%q), at most 72; move the rest to Info", st.Key, len(ui.Help), ui.Help)
		}
		if strings.Count(ui.Help, ". ") > 2 {
			t.Errorf("%s: help has several sentences: %q", st.Key, ui.Help)
		}
	}
	e, _, _, _ := sysEnv(t, true)
	_, page := e.do(t, "GET", "/settings/system", "admin", nil)
	if strings.Contains(page, "Applies after a restart.") {
		t.Error("the per-field restart line is back")
	}
}

// Why: touch and keyboard users cannot hover. The longer text is a native popover opened by a
// button with a name, so it works on a phone and a screen reader finds it.
func TestSystemSettingsInfoPopoversAreAccessible(t *testing.T) {
	e, _, _, _ := sysEnv(t, true)
	_, page := e.do(t, "GET", "/settings/system", "admin", nil)
	targets := regexp.MustCompile(`popovertarget="([^"]+)"`).FindAllStringSubmatch(page, -1)
	if len(targets) < 8 {
		t.Fatalf("only %d info buttons", len(targets))
	}
	seen := map[string]bool{}
	for _, m := range targets {
		id := m[1]
		if seen[id] {
			t.Errorf("duplicate popover target %s", id)
		}
		seen[id] = true
		if n := strings.Count(page, `id="`+id+`" popover`); n != 1 {
			t.Errorf("popover %s exists %d times", id, n)
		}
	}
	if !strings.Contains(page, `<button type="button" class="uinfo" popovertarget="info-DEVICE_NETWORKS" aria-expanded="false" aria-controls="info-DEVICE_NETWORKS" aria-label="About Device networks">i</button>`) {
		t.Error("the info button lacks its name, state or target")
	}
	if !strings.Contains(page, `role="note"`) {
		t.Error("the popover text is not a note")
	}
}

// Why: a setting fixed by the container configuration used to look like an editable input.
// It now shows the Environment badge and "Set outside the app." (the variable is in the Advanced table), and has no input at all.
func TestSystemSettingsLockedFieldIsReadOnlyWithABadge(t *testing.T) {
	e, _, _, _ := sysEnvFull(t, true, nil, "TASMOFLEET_METRICS_TOKEN=fake-env-token-6")
	_, page := e.do(t, "GET", "/settings/system", "admin", nil)
	in := fieldHTML(t, page, "METRICS_TOKEN")
	if strings.Contains(in, "<input") || strings.Contains(in, "<textarea") {
		t.Errorf("a locked field has a control: %.300s", in)
	}
	for _, want := range []string{"Environment", "Set outside the app."} {
		if !strings.Contains(in, want) {
			t.Errorf("locked field lacks %q: %.400s", want, in)
		}
	}
	if strings.Contains(in, "TASMOFLEET_") {
		t.Errorf("a locked field names the variable (that is the Advanced table's job): %.400s", in)
	}
	if strings.Contains(page, "fake-env-token-6") {
		t.Error("the environment token leaked into the page")
	}
}

// Why: boxes next to switches were inconsistent. Every on/off setting is a switch, and each still
// carries the b.KEY marker so that "off" is saved.
func TestSystemSettingsOnOffSettingsAreSwitches(t *testing.T) {
	e, _, _, _ := sysEnv(t, true)
	_, page := e.do(t, "GET", "/settings/system", "admin", nil)
	n := 0
	for _, f := range sysconfig.Fields() {
		if !f.Bool {
			continue
		}
		n++
		in := fieldHTML(t, page, f.Key)
		if !strings.Contains(in, `role="switch"`) || !strings.Contains(in, `name="v.`+f.Key+`"`) || !strings.Contains(in, `name="b.`+f.Key+`"`) {
			t.Errorf("%s is not a switch with its marker: %.300s", f.Key, in)
		}
		if strings.Contains(in, `class="ucheck`) {
			t.Errorf("%s is still a checkbox", f.Key)
		}
	}
	if n == 0 {
		t.Fatal("no on/off settings found")
	}
}

// Why: scan interval and networks do nothing while the scan is off. They stay in the form (and are
// posted, so nothing is lost) but are marked as depending on the switch, which the page dims.
func TestSystemSettingsDependentFieldsFollowTheirSwitch(t *testing.T) {
	e, _, _, _ := sysEnv(t, true)
	_, page := e.do(t, "GET", "/settings/system", "admin", nil)
	dep := regexp.MustCompile(`data-depends="v\.DISCOVERY_SCAN"`).FindStringIndex(page)
	if dep == nil {
		t.Fatal("no dependent group for the scheduled scan")
	}
	rest := page[dep[1]:]
	for _, name := range []string{`name="v.DISCOVERY_SCAN_INTERVAL"`, `name="v.DISCOVERY_SCAN_CIDRS"`} {
		if !strings.Contains(rest, name) {
			t.Errorf("%s is not inside the dependent group", name)
		}
	}
	if !strings.Contains(page, `data-depends="v.AUTH_MODE=oidc"`) {
		t.Error("the identity provider cards must depend on the sign-in mode")
	}
	if !strings.Contains(page, `data-depends="v.METRICS_ENABLED"`) {
		t.Error("the scrape token must depend on the metrics switch")
	}
}

// Why: the danger zone sat inside the form directly above Save, and the container list is
// read-only data. Both belong outside the form, on the Advanced tab.
func TestSystemSettingsDangerZoneAndContainerListAreOutsideTheForm(t *testing.T) {
	e, _, _, _ := sysEnv(t, true)
	_, page := e.do(t, "GET", "/settings/system?tab=advanced", "admin", nil)
	form := formBody(t, page)
	for _, s := range []string{"Reset all settings", "Reset settings", "Set by the container"} {
		if strings.Contains(form, s) {
			t.Errorf("%q is inside the settings form", s)
		}
		if !strings.Contains(page, s) {
			t.Errorf("%q is missing from the Advanced tab", s)
		}
	}
	// and only on Advanced: another tab keeps it hidden
	_, page = e.do(t, "GET", "/settings/system?tab=mqtt", "admin", nil)
	i := strings.Index(page, `id="after-advanced"`)
	if i < 0 || !strings.Contains(page[i-80:i+80], "hidden") {
		t.Error("the Advanced extras must be hidden while another tab is shown")
	}
}

// Why: one page-wide Save, in a bar that lists the tabs with unsaved changes (script) and works
// without script: Discard and Save sit in the form, once.
func TestSystemSettingsHasOneSaveBarInsideTheForm(t *testing.T) {
	e, _, _, _ := sysEnv(t, true)
	_, page := e.do(t, "GET", "/settings/system", "admin", nil)
	form := formBody(t, page)
	if strings.Count(form, `data-sys-bar`) != 1 || strings.Count(form, ">Save settings</button>") != 1 {
		t.Errorf("want one save bar with one Save button in the form")
	}
	if !strings.Contains(form, `>Discard</a>`) || !strings.Contains(form, "No unsaved changes") {
		t.Error("the bar lacks Discard or its idle text")
	}
}

// Why: on a phone the tabs scroll sideways. A section picker (a select) replaces the strip, and
// lists the same six sections.
func TestSystemSettingsOffersASectionPickerForPhones(t *testing.T) {
	e, _, _, _ := sysEnv(t, true)
	_, page := e.do(t, "GET", "/settings/system?tab=mqtt", "admin", nil)
	i := strings.Index(page, `data-sys-picker`)
	if i < 0 {
		t.Fatal("no section picker")
	}
	sel := page[i:]
	sel = sel[:strings.Index(sel, "</select>")]
	if strings.Count(sel, "<option") != 6 || !strings.Contains(sel, `value="mqtt" selected`) {
		t.Errorf("the picker must list all six sections with the current one selected: %s", sel)
	}
}

// Why (#601): the schedule is weekdays and a time of day. Ticking Monday and Wednesday and picking
// 04:30 stores exactly that; unticking every day is a real choice (manual only) and must be saved, not
// ignored; a time that is no time of day is a field error and writes nothing.
func TestSystemSettingsBackupDaysAndTimeAreSaved(t *testing.T) {
	post := func(t *testing.T, form url.Values) (*sysconfig.Service, int, string) {
		t.Helper()
		e, svc, _, _ := sysEnvFull(t, true, func(d *Deps) { d.BackupFleet = &fakeFleet{} })
		form.Set("csrf", "tok")
		r, body := e.do(t, "POST", "/devices/backups", "admin", form)
		return svc, r.StatusCode, body
	}
	svc, code, _ := post(t, url.Values{"m.BACKUP_DAYS": {"1"}, "v.BACKUP_DAYS": {"mon", "wed"}, "v.BACKUP_TIME": {"04:30"}})
	if sc := svc.Snapshot().BackupSchedule(); code != 303 || sc.Days.String() != "mon,wed" || sc.Clock() != "04:30" {
		t.Fatalf("mon+wed at 04:30: %d, %+v", code, sc)
	}
	svc, code, _ = post(t, url.Values{"m.BACKUP_DAYS": {"1"}, "v.BACKUP_TIME": {"04:30"}})
	if code != 303 || !svc.Snapshot().BackupSchedule().Off() {
		t.Fatalf("no day ticked is manual only: %d, %+v", code, svc.Snapshot().BackupSchedule())
	}
	svc, code, body := post(t, url.Values{"m.BACKUP_DAYS": {"1"}, "v.BACKUP_DAYS": {"mon"}, "v.BACKUP_TIME": {"25:00"}})
	if code != 422 || !strings.Contains(body, "HH:MM") || !svc.Snapshot().BackupSchedule().Off() {
		t.Fatalf("a time that does not exist: %d, schedule %+v; want a field error and nothing stored", code, svc.Snapshot().BackupSchedule())
	}
	if _, code, _ := post(t, url.Values{"m.BACKUP_DAYS": {"1"}, "v.BACKUP_DAYS": {"mon", "someday"}}); code != 422 {
		t.Errorf("an unknown weekday: %d, want 422", code)
	}
}

// Why (#601, accessible, no JavaScript): the weekday chips are real checkboxes in a labelled group,
// Monday first, one per day, with the full day name for screen readers; the time is a time input
// holding the stored value; and the page says whose clock the time is on.
// Why (#1119): the chips show two letters so seven fit one row; the full name is the input's aria-label (a screen
// reader hears "Monday, checkbox", not "Mo Monday"), and the clock is said once, in the schedule note.
func TestBackupScheduleControlsAreChipsAndATimeInput(t *testing.T) {
	e := fleetEnv(t, &fakeFleet{}, "TASMOFLEET_BACKUP_TIME=04:30")
	_, page := e.do(t, "GET", "/devices/backups", "admin", nil)
	card := cardOf(t, page, "schedule")
	if !strings.Contains(card, `role="group" aria-label="Backup days"`) || !strings.Contains(card, `name="m.BACKUP_DAYS" value="1"`) {
		t.Errorf("the days are not a labelled checkbox group: %s", card)
	}
	last := -1
	for _, d := range []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"} {
		box := `name="v.BACKUP_DAYS" value="` + d + `" checked`
		i := strings.Index(card, box)
		if i < 0 {
			t.Errorf("%s is not ticked for a schedule on every day", d)
			continue
		}
		if i < last {
			t.Errorf("%s is out of week order", d)
		}
		last = i
	}
	for _, want := range []string{">Mo<", ">Su<", `class="cks chips days"`, `type="time" name="v.BACKUP_TIME"`, `value="04:30"`, "Times are on the server&#39;s clock"} {
		if !strings.Contains(card, want) && !strings.Contains(card, strings.ReplaceAll(want, "&#39;", "'")) {
			t.Errorf("schedule card lacks %q", want)
		}
	}
	for d, full := range dayFull {
		if want := `name="v.BACKUP_DAYS" value="` + d + `" checked aria-label="` + full + `"`; !strings.Contains(card, want) {
			t.Errorf("the %s box has no aria-label %q: %s", d, full, card)
		}
		if strings.Contains(card, `sr-only"> `+full) {
			t.Errorf("%s is also hidden text next to the aria-label, a screen reader would read it twice", full)
		}
	}
	if n := strings.Count(html.UnescapeString(visibleText(page)), "server's clock"); n != 1 {
		t.Errorf("the device backups page says the server's clock %d times, want once", n)
	}
	if strings.Contains(page, `name="sw.BACKUP`) || strings.Contains(page, `name="v.BACKUP_INTERVAL"`) {
		t.Error("the interval and its switch are gone")
	}
	// A manual-only schedule shows no ticked day.
	_, off := fleetEnvManual(t, &fakeFleet{}).do(t, "GET", "/devices/backups", "admin", nil)
	if strings.Contains(cardOf(t, off, "schedule"), `name="v.BACKUP_DAYS" value="mon" checked`) {
		t.Error("manual only must show no ticked day")
	}
}

// Why: "Upstream sources" was free text although the set is fixed. One checkbox per known source;
// a save with none ticked stores none instead of silently keeping the old value.
func TestSystemSettingsFirmwareSourcesAreCheckboxes(t *testing.T) {
	e, svc, _, _ := sysEnv(t, true)
	_, page := e.do(t, "GET", "/settings/system?tab=advanced", "admin", nil)
	for _, src := range config.KnownFirmwareSources() {
		if !strings.Contains(page, `name="v.FIRMWARE_SOURCES" value="`+src+`"`) {
			t.Errorf("no checkbox for source %s", src)
		}
	}
	r, _ := e.do(t, "POST", "/settings/system", "admin", url.Values{"csrf": {"tok"}, "m.FIRMWARE_SOURCES": {"1"}, "v.FIRMWARE_SOURCES": {config.KnownFirmwareSources()[0]}})
	if r.StatusCode != 303 {
		t.Fatalf("one source: %d", r.StatusCode)
	}
	if got := svc.Snapshot().FWSources; len(got) != 1 {
		t.Errorf("sources %v", got)
	}
	// Unticking every box is a real choice (no source) and must be saved, not ignored.
	if r, _ := e.do(t, "POST", "/settings/system", "admin", url.Values{"csrf": {"tok"}, "m.FIRMWARE_SOURCES": {"1"}}); r.StatusCode != 303 || len(svc.Snapshot().FWSources) != 0 {
		t.Errorf("no source ticked: %d, sources %v", r.StatusCode, svc.Snapshot().FWSources)
	}
	if r, _ := e.do(t, "POST", "/settings/system", "admin", url.Values{"csrf": {"tok"}, "m.BACKUP_KEEP": {"1"}}); r.StatusCode != 400 {
		t.Errorf("a marker for a setting without choices: %d, want 400", r.StatusCode)
	}
}

// Why: the SSO test button posts the whole form, which now carries the broker parts as well. Before, the form's own extra fields made the SSO test answer 400.
func TestSystemSettingsSSOTestAcceptsTheWholeForm(t *testing.T) {
	e, _, _, _ := sysEnv(t, true)
	r, body := e.do(t, "POST", "/settings/system/sso-test", "admin", url.Values{"csrf": {"tok"}, "v.OIDC_ISSUER": {"https://idp.example/"},
		"mqtt.host": {"broker.lan"}, "mqtt.port": {"1883"}})
	if r.StatusCode != 200 || !strings.Contains(body, "Discovery OK") {
		t.Fatalf("status %d", r.StatusCode)
	}
}

// Why (#718): the help under Issuer URL said "With the trailing slash.", which is Authentik's form
// and not a rule. Discovery compares the issuer with the "issuer" of the provider's discovery
// document exactly, at the test button and at start, so a provider whose issuer has no slash
// (Keycloak's realm URL is said to be one) fails once the help's advice is followed. The first half
// shows that rule against a provider without a slash; the second keeps the copy telling it: the
// value is exactly what the provider publishes, and a slash is named only as a provider's detail.
func TestIssuerHelpDoesNotPrescribeATrailingSlash(t *testing.T) {
	var idp *httptest.Server
	idp = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/realms/home/.well-known/openid-configuration" {
			http.NotFound(w, r)
			return
		}
		_, _ = fmt.Fprintf(w, `{"issuer":%q,"authorization_endpoint":%q,"token_endpoint":%q,"jwks_uri":%q}`,
			idp.URL+"/realms/home", idp.URL+"/auth", idp.URL+"/token", idp.URL+"/keys")
	}))
	t.Cleanup(idp.Close)
	anyAddr := func(netip.Addr) bool { return true } // the provider is a loopback listener of this test
	if _, err := auth.CheckIssuer(context.Background(), idp.URL+"/realms/home", anyAddr); err != nil {
		t.Fatalf("the issuer exactly as published must pass discovery: %v", err)
	}
	if _, err := auth.CheckIssuer(context.Background(), idp.URL+"/realms/home/", anyAddr); err == nil {
		t.Fatal("a slash added to a published issuer without one must fail discovery")
	}

	f, _ := sysconfig.Lookup("OIDC_ISSUER")
	card := sysFieldCopy("OIDC_ISSUER")
	for name, text := range map[string]string{"card term and help": card.Term + " " + card.Help, "card info": card.Info, "field help": f.Help} {
		if strings.Contains(strings.ToLower(text), "with the trailing slash") {
			t.Errorf("%s still prescribes the slash: %q", name, text)
		}
		if strings.Contains(text, "slash") && !strings.Contains(text, "Authentik") {
			t.Errorf("%s names the trailing slash without saying it is Authentik's form: %q", name, text)
		}
		if !strings.Contains(strings.ToLower(text), "issuer") {
			t.Errorf("%s must say the value is the issuer the provider publishes: %q", name, text)
		}
	}
}

// Why: eight sign-in settings ask the admin to confirm, and nothing said so until Save. Cards
// whose settings need it carry the badge; the discovery test sits next to the issuer it tests.
func TestSystemSettingsSignInCardsSayWhatTheyAsk(t *testing.T) {
	e, _, _, _ := sysEnv(t, true)
	_, page := e.do(t, "GET", "/settings/system?tab=signin", "admin", nil)
	// The approved mockup puts the badges once in each card's header (#338, overriding #337 item 2).
	page = page[strings.Index(page, `id="sec-signin"`):strings.Index(page, `id="sec-advanced"`)]
	if n := strings.Count(page, "Asks you to confirm"); n != 3 {
		t.Errorf("%d confirm badges, want 3 (mode, identity provider, roles), none on fields", n)
	}
	// #1114: "Needs restart" sits in the label row of each setting, never in a card header (one place, one word)
	if strings.Contains(page, ">Restart<") {
		t.Error("a bare Restart badge is back")
	}
	if n := strings.Count(page, ">Needs restart<"); n != 11 {
		t.Errorf("%d Needs restart badges on the Sign-in tab, want 11 (one per setting)", n)
	}
	issuer := strings.Index(page, `data-key="OIDC_ISSUER"`)
	test := strings.Index(page, "Test sign-in provider")
	client := strings.Index(page, `data-key="OIDC_CLIENT_ID"`)
	if issuer >= test || test >= client {
		t.Errorf("Test sign-in provider must sit right after the issuer (issuer %d, test %d, client %d)", issuer, test, client)
	}
}

// Why: the form always posts the broker fields, so "Reset to default" on the broker host used to
// compose a URL and clear it in the same request, which the server refuses. The reset must win.
func TestSystemSettingsResetOfTheBrokerWinsOverTheBrokerFields(t *testing.T) {
	e, svc, _, _ := sysEnv(t, true)
	r, body := e.do(t, "POST", "/settings/system", "admin", url.Values{"csrf": {"tok"}, "clear.MQTT_URL": {"1"}, "clear.MQTT_PASSWORD": {"1"}, "mqtt.host": {"broker.lan"}, "mqtt.port": {"1883"}})
	if r.StatusCode != 303 {
		t.Fatalf("status %d %s", r.StatusCode, body)
	}
	if got := svc.Snapshot().MQTTURL; got != "" {
		t.Errorf("MQTT_URL %q, want the default (off)", got)
	}
}

// Why: the first firmware source is the primary one, but the checkboxes are drawn in the order of
// the known sources. A save that changes nothing must not reorder the stored list (it would count
// as a change: restart notice, audit entry); a real change keeps the stored order.
func TestKeepSourceOrderDoesNotReorderTheStoredSources(t *testing.T) {
	for _, c := range []struct{ posted, current, want string }{
		{"github,ota.tasmota.com", "ota.tasmota.com,github", "ota.tasmota.com,github"}, // same set: untouched
		{"github", "ota.tasmota.com,github", "github"},                                 // one removed
		{"github,ota.tasmota.com", "ota.tasmota.com", "ota.tasmota.com,github"},        // one added: appended
		{"", "github", ""}, // none ticked
	} {
		if got := keepSourceOrder(c.posted, c.current); got != c.want {
			t.Errorf("posted %q, stored %q: %q, want %q", c.posted, c.current, got, c.want)
		}
	}
	e, svc, _, _ := sysEnv(t, true)
	if _, err := svc.Apply(t.Context(), sysconfig.Request{Actor: "admin", StepUp: sysconfig.StepUp{Done: true, Possible: true},
		Values: map[string]string{"FIRMWARE_SOURCES": "ota.tasmota.com,github"}}); err != nil {
		t.Fatal(err)
	}
	e.do(t, "POST", "/settings/system", "admin", url.Values{"csrf": {"tok"}, "m.FIRMWARE_SOURCES": {"1"}, "v.FIRMWARE_SOURCES": {"github", "ota.tasmota.com"}})
	if got := svc.Snapshot().FWSources; len(got) != 2 || got[0] != "ota.tasmota.com" {
		t.Errorf("sources %v: the primary source changed", got)
	}
}

// Why: a stored secret that is not used until it is entered again, and a restart-only change that
// is still waiting, must be visible at the field, not only in the page banner.
func TestSettingFieldShowsNoticeAndPendingRestart(t *testing.T) {
	d := sysFieldData(sysRow{FieldState: sysconfig.FieldState{Field: sysconfig.Field{Key: "OIDC_CLIENT_SECRET", Label: "Client secret"}, NeedsReentry: true, Skipped: "enter the secret again", PendingRestart: true}})
	if d.Notice != "enter the secret again" || !d.Pending {
		t.Errorf("notice %q, pending %v", d.Notice, d.Pending)
	}
}

// Why: a setting that no card names yet (a new sysconfig field) must show up next to its relatives
// by group, not only in Advanced; and the settings text area warning sits with the health checks.
func TestSystemSettingsNewFieldsLandByGroup(t *testing.T) {
	if tab, card := sysPlace("CR_WARN_PERCENT"); sysLayout[tab].Cards[card].ID != "health" {
		t.Errorf("CR_WARN_PERCENT is on card %s", sysLayout[tab].Cards[card].ID)
	}
	// without an explicit key, a health-group field still lands on the health card
	sysGroupOnly := sysconfig.Field{Key: "TEST_ONLY_HEALTH", Group: sysconfig.GroupHealth}
	if sysGroupCard[sysGroupOnly.Group] != "health" {
		t.Error("the Health group has no card")
	}
}

// Why (#337): "Reset to default" on a field whose value is the default has nothing to reset.
func TestSystemSettingsResetIsOfferedOnlyWhenTheValueDiffersFromTheDefault(t *testing.T) {
	stored := func(key, val string) sysRow {
		return sysRow{FieldState: sysconfig.FieldState{Field: sysconfig.Field{Key: key}, Value: val, Source: "stored"}}
	}
	if sysCanReset(stored("OIDC_GROUPS_CLAIM", config.DefaultValue("OIDC_GROUPS_CLAIM"))) {
		t.Error("a stored value equal to the default must not offer a reset")
	}
	if !sysCanReset(stored("OIDC_GROUPS_CLAIM", "roles")) {
		t.Error("a stored value that differs must offer a reset")
	}
	if sysCanReset(sysRow{FieldState: sysconfig.FieldState{Field: sysconfig.Field{Key: "OIDC_GROUPS_CLAIM"}, Source: "default"}}) {
		t.Error("a value that was never stored has nothing to reset")
	}
}

// Why (#338, approved mockup v8): Sign-in mode is a full-width strip, Identity provider takes two
// columns and Roles and claims the third; the mode card holds its Restart and confirm badges in the
// header and says PUBLIC_URL below the choices, with no field label row (no lone reset line).
func TestSystemSettingsSignInTabFollowsTheMockup(t *testing.T) {
	for _, d := range sysLayout {
		if d.Slug != "signin" {
			continue
		}
		if !slices.Equal(d.Spans, []int{ui.SpanAll, 2, 1}) {
			t.Errorf("sign-in stacks %v, want full width, two columns, one", d.Spans)
		}
		for _, c := range d.Cards {
			if want := map[string]int{"mode": 0, "idp": 1, "roles": 2}[c.ID]; c.Stack != want {
				t.Errorf("card %s in stack %d, want %d", c.ID, c.Stack, want)
			}
		}
	}
	e, _, _, _ := sysEnv(t, true)
	_, page := e.do(t, "GET", "/settings/system?tab=signin", "admin", nil)
	i := strings.Index(page, `id="card-mode"`)
	mode := page[i : i+strings.Index(page[i:], `id="card-idp"`)]
	if strings.Count(mode, "Asks you to confirm") != 1 || strings.Count(mode, ">Needs restart<") != 1 {
		t.Error("the mode card carries one confirm badge in its header and one Needs restart badge")
	}
	// #1375: the badge shares the label row with the field's label, as on every other field, and the row sits above the cards.
	lrow := regexp.MustCompile(`(?s)<div class="lrow">(.*?)</div>`).FindStringSubmatch(mode)
	if lrow == nil || !strings.Contains(lrow[1], `class="lbl"`) || !strings.Contains(lrow[1], ">Needs restart<") || strings.Index(mode, `class="lrow"`) > strings.Index(mode, "rcards") {
		t.Errorf("Needs restart must sit in a label row that has the field's label, above the cards: %.400s", mode)
	}
	if strings.Contains(mode, `srst`) {
		t.Error("the radio cards have no reset")
	}
	if !strings.Contains(mode, "The local admin always works as a fallback. Single sign-on needs the public address, which is set outside the app.") || strings.Index(mode, "The local admin always works") < strings.Index(mode, "rcards") {
		t.Error("the fallback note sits below the choices")
	}
}

// Why (#338, mockup): the Backups page always has the card of deleted devices' backups, with its
// empty text, and Advanced shows the container settings as a card, always visible (#350: no disclosure) in two
// one table (#1114: key, value, source).
func TestSystemSettingsBackupsAndAdvancedFollowTheMockup(t *testing.T) {
	e, _, _, _ := storageEnv(t)
	_, page := e.do(t, "GET", "/devices/backups", "admin", nil)
	if !strings.Contains(page, `id="card-orphans"`) {
		t.Error("the deleted devices card is missing")
	}
	e2, _, _, _ := sysEnv(t, true)
	_, page = e2.do(t, "GET", "/settings/system?tab=advanced", "admin", nil)
	for _, w := range []string{`id="card-container"`, "Read-only. Change them in the container configuration.", "Bootstrap settings (listeners"} {
		if !strings.Contains(page, w) {
			t.Errorf("Advanced lacks %q", w)
		}
	}
	// Why: a disclosure hid the whole list; the table must be visible without a click.
	if strings.Contains(page, "container settings</summary>") || strings.Contains(page, "sys-container") {
		t.Error("the container settings are behind a disclosure again")
	}
	card := page[strings.Index(page, `id="card-container"`):]
	if n := strings.Count(card[:strings.Index(card, "</section>")], "<table "); n != 1 {
		t.Errorf("container card has %d tables, want 1", n)
	}
}

// Why (review of #333): after a refused save the page shows the NEW broker, but the server still
// wants the person to keep, re-enter or remove the password. The option must compare with the SAVED
// broker (data attributes), stay ticked as it was posted, and exist for the single URL field too.
func TestSystemSettingsKeepPasswordOptionSurvivesARefusedSave(t *testing.T) {
	e, _, _, _ := sysEnv(t, true)
	r, page := e.do(t, "POST", "/settings/system?tab=mqtt", "admin", url.Values{"csrf": {"tok"},
		"mqtt.host": {"new.lan"}, "mqtt.port": {"1883"}, "reuse.MQTT_PASSWORD": {"1"}, "v.BACKUP_KEEP": {"not-a-number"}})
	if r.StatusCode != 422 {
		t.Fatalf("status %d, want the page again with an error", r.StatusCode)
	}
	if !strings.Contains(page, `data-stored-host="broker.lan"`) || !strings.Contains(page, `value="new.lan"`) {
		t.Error("the option compares with the saved broker while the field shows the new one")
	}
	if !regexp.MustCompile(`name="reuse.MQTT_PASSWORD" value="1" checked`).MatchString(page) {
		t.Error("the ticked option must come back ticked")
	}
	// the single URL field (a stored URL the parts cannot hold) offers the option too
	_, page = e.do(t, "POST", "/settings/system?tab=mqtt", "admin", url.Values{"csrf": {"tok"},
		"v.MQTT_URL": {"tcp://broker.lan/path"}, "v.BACKUP_KEEP": {"not-a-number"}})
	if !strings.Contains(page, `name="v.MQTT_URL"`) || !strings.Contains(page, `name="reuse.MQTT_PASSWORD"`) {
		t.Error("the single URL field lacks the keep option")
	}
}

// Why (#990): a save bar that is on screen all the time is sticky, so it covers whatever scrolls behind it;
// on System > MQTT it covered the lower part of the Device MQTT passwords card with nothing edited. Every
// page with a save bar therefore asks sysform.js to show it only while the form has unsaved changes
// (data-sbar-auto, the #949 mechanism). The exception is an answer that shows values that were NOT saved
// (a refused save): sysform.js would call them the starting values and hide the bar, and Save would be gone
// exactly when the person needs it again, so that answer carries no data-sbar-auto.
func TestEverySaveBarShowsOnlyWhileDirtyButStaysAfterARefusedSave(t *testing.T) {
	s := snapSetup(t, true)
	for _, c := range []struct{ name, path, refused string }{
		{"settings", "/settings/system?tab=mqtt", "v.FIRMWARE_KEEP_RELEASES"},
		{"snapshots", "/settings/system/snapshots", "v.SNAPSHOT_KEEP"},
		{"backups", "/devices/backups", "v.BACKUP_KEEP"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, body := s.do(t, "GET", c.path, "admin", nil)
			if !strings.Contains(body, "data-sys-bar data-sbar-auto") {
				t.Errorf("the save bar does not ask to be hidden while the form is clean: %s", between(body, "data-sys-bar", ">"))
			}
			post := strings.SplitN(c.path, "?", 2)[0]
			r, body := s.do(t, "POST", post, "admin", url.Values{"csrf": {"tok"}, c.refused: {"nope"}})
			if r.StatusCode != http.StatusUnprocessableEntity {
				t.Fatalf("a refused save answers %d, want 422 with the page", r.StatusCode)
			}
			if !strings.Contains(body, "data-sys-bar") || strings.Contains(body, "data-sbar-auto") {
				t.Errorf("after a refused save the bar must stay visible (no data-sbar-auto): %s", between(body, "data-sys-bar", ">"))
			}
		})
	}
}

// signInCardOf is the HTML of one settings card: from its opening tag to the next card's.
func signInCardOf(t *testing.T, page, id string) (open, whole string) {
	t.Helper()
	i := strings.Index(page, `id="card-`+id+`"`)
	if i < 0 {
		t.Fatalf("no card %s on the page", id)
	}
	start := strings.LastIndex(page[:i], "<section")
	end := i + strings.Index(page[i:], ">") + 1
	rest := page[end:]
	if j := strings.Index(rest, "</section>"); j >= 0 {
		rest = rest[:j]
	}
	return page[start:end], page[start:end] + rest
}

// cardIsOff says whether the server rendered the card inactive: the is-off class and inert, the pair
// sysform.js sets in the browser. Without JavaScript this is the only place the state can come from.
func cardIsOff(open string) bool {
	return strings.Contains(open, "is-off") && strings.Contains(open, " inert")
}

// Why (#1087): the Sign-in tab said "Disabled while Local accounts is selected" in every mode and the
// inactive state only existed in the browser, where a mode fixed by the environment has no control to
// read. So behind a proxy the page claimed Local accounts was selected, and a person with no JavaScript
// never saw a card dimmed. The cards follow the mode that is configured, rendered by the server: the
// identity provider counts only with single sign-on, and the roles card counts with single sign-on and
// with the proxy (header mode takes the role from ADMIN_GROUPS and OPERATOR_GROUPS), so only local
// accounts make it inactive. An admin must not edit fields that do nothing, nor be told that the
// settings that grant rights do nothing.
func TestSignInTabCardsFollowTheConfiguredMode(t *testing.T) {
	header := []string{"TASMOFLEET_AUTH_MODE=header", "TASMOFLEET_TRUSTED_PROXIES=127.0.0.1/32", "TASMOFLEET_ADMIN_GROUPS=adm"}
	oidc := []string{"TASMOFLEET_AUTH_MODE=oidc", "TASMOFLEET_PUBLIC_URL=https://tf.example", "TASMOFLEET_OIDC_ISSUER=https://idp.example/",
		"TASMOFLEET_OIDC_CLIENT_ID=tasmofleet", "TASMOFLEET_OIDC_CLIENT_SECRET=fake-env-secret-1087", "TASMOFLEET_ADMIN_GROUPS=adm"}
	cases := []struct {
		name               string
		env                []string
		post               url.Values // a refused save, shown again
		idpOff, rolesOff   bool
		modeWords, notWord string
	}{
		{name: "header, locked by the environment", env: header, idpOff: true, rolesOff: false, modeWords: "Sign-in is handled by your proxy (header)", notWord: "Local accounts is selected"},
		{name: "local, stored", env: nil, idpOff: true, rolesOff: true},
		{name: "local, locked", env: []string{"TASMOFLEET_AUTH_MODE=local"}, idpOff: true, rolesOff: true, modeWords: "Local accounts"},
		{name: "oidc, locked", env: oidc, idpOff: false, rolesOff: false, modeWords: "Single sign-on"},
		// A refused save is drawn again with what was posted: after picking single sign-on the fields to correct
		// must be reachable, with or without JavaScript.
		{name: "oidc posted, refused", env: nil, post: url.Values{"csrf": {"tok"}, "v.AUTH_MODE": {"oidc"}, "v.OIDC_ISSUER": {"https://idp.example/"}}, idpOff: false, rolesOff: false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e, _, _, _ := sysEnvWith(t, true, c.env...)
			method, form := "GET", url.Values(nil)
			if c.post != nil {
				method, form = "POST", c.post
			}
			_, page := e.do(t, method, "/settings/system?tab=signin", "admin", form)
			idp, idpAll := signInCardOf(t, page, "idp")
			roles, _ := signInCardOf(t, page, "roles")
			if got := cardIsOff(idp); got != c.idpOff {
				t.Errorf("identity provider card inactive = %v, want %v: %s", got, c.idpOff, idp)
			}
			if got := cardIsOff(roles); got != c.rolesOff {
				t.Errorf("roles card inactive = %v, want %v: %s", got, c.rolesOff, roles)
			}
			if !strings.Contains(idpAll, "Only used with single sign-on.") || strings.Contains(page, "Disabled while Local accounts") {
				t.Errorf("the sign-in provider note must say when the card is used, not claim a mode: %.120s", idpAll[strings.Index(idpAll, "<h2>"):])
			}
			_, mode := signInCardOf(t, page, "mode")
			if c.modeWords != "" && !strings.Contains(pageText(mode), c.modeWords) {
				t.Errorf("the locked mode must be shown in words (%q):\n%s", c.modeWords, pageText(mode))
			}
			if c.notWord != "" && strings.Contains(pageText(page), c.notWord) {
				t.Errorf("the page claims %q", c.notWord)
			}
			if strings.Contains(mode, `>header<`) || strings.Contains(mode, `>oidc<`) {
				t.Errorf("the locked mode shows its raw value: %s", pageText(mode))
			}
		})
	}
}

// Why (#1087): the badge "Asks you to confirm" promises that saving this card needs the admin's password.
// A card with nothing in it that can be saved (the mode is fixed by the environment) makes no such request;
// the badge made the page ask for a confirmation it never would. The editable cards keep it.
func TestLockedModeCardDoesNotAskToConfirm(t *testing.T) {
	locked, _, _, _ := sysEnvWith(t, true, "TASMOFLEET_AUTH_MODE=header", "TASMOFLEET_TRUSTED_PROXIES=127.0.0.1/32", "TASMOFLEET_ADMIN_GROUPS=adm")
	_, page := locked.do(t, "GET", "/settings/system?tab=signin", "admin", nil)
	if _, mode := signInCardOf(t, page, "mode"); strings.Contains(mode, "Asks you to confirm") {
		t.Errorf("the locked mode card asks to confirm, but nothing on it can be saved:\n%s", pageText(mode))
	}
	if _, idp := signInCardOf(t, page, "idp"); !strings.Contains(idp, "Asks you to confirm") {
		t.Error("the identity provider card can still be saved: it keeps its badge")
	}
	free, _, _, _ := sysEnv(t, true)
	_, page = free.do(t, "GET", "/settings/system?tab=signin", "admin", nil)
	if _, mode := signInCardOf(t, page, "mode"); !strings.Contains(mode, "Asks you to confirm") {
		t.Error("an editable mode card keeps its badge")
	}
}

// Why (#1087): sysform.js and the server read one rule string. The server's reading decides the state without
// JavaScript and with a mode fixed by the environment, so it must agree with the script on every form the
// cards use: a switch ("v.KEY"), a value ("v.KEY=val") and the other values ("v.KEY!=val"). A locked row is
// judged by its configured value, an editable one by what the form shows (the posted value).
func TestSysRuleOnReadsTheSameRulesAsTheScript(t *testing.T) {
	rows := map[string]sysRow{
		"SWITCH_ON":  {Posted: "true"},
		"SWITCH_OFF": {Posted: "false"},
		"MODE":       {Posted: "oidc"},
		"LOCKED":     {Posted: "oidc", FieldState: sysconfig.FieldState{Locked: true, Value: "header"}},
	}
	for rule, want := range map[string]bool{
		"v.SWITCH_ON": true, "v.SWITCH_OFF": false,
		"v.MODE=oidc": true, "v.MODE=local": false,
		"v.MODE!=oidc": false, "v.MODE!=local": true,
		"v.LOCKED=header": true, "v.LOCKED=oidc": false, "v.LOCKED!=local": true,
		"v.NOWHERE=oidc": true, // no such setting: the rule says nothing, so the card stays on (the script's null case)
	} {
		if got := sysRuleOn(rule, rows); got != want {
			t.Errorf("sysRuleOn(%q) = %v, want %v", rule, got, want)
		}
	}
}

// storedOIDC is single sign-on saved in the database (not set by the environment), the way an admin leaves it
// after choosing the card in the UI. PUBLIC_URL comes from the environment, as it must.
func storedOIDC() map[string]store.SystemSetting {
	return map[string]store.SystemSetting{
		"AUTH_MODE":          {Key: "AUTH_MODE", Value: "oidc"},
		"OIDC_ISSUER":        {Key: "OIDC_ISSUER", Value: "https://idp.example/"},
		"OIDC_CLIENT_ID":     {Key: "OIDC_CLIENT_ID", Value: "tasmofleet"},
		"OIDC_CLIENT_SECRET": {Key: "OIDC_CLIENT_SECRET", Value: "fake-stored-secret-1220", Secret: true, Target: "idp.example:443"},
		"ADMIN_GROUPS":       {Key: "ADMIN_GROUPS", Value: "adm"},
	}
}

// modeCardText is the readable text of the Sign-in mode card.
func modeCardText(t *testing.T, page string) string {
	t.Helper()
	_, mode := signInCardOf(t, page, "mode")
	return pageText(mode)
}

// Why (#1220, follow-up of #1087): when the mode is saved from the UI, the only sign of the mode in use was the
// checked card, and that card follows what the admin clicked or posted. So in single sign-on mode the page never
// said so in words, and while the admin changed the choice before Save nothing said which mode was running. An
// admin must be able to read which sign-in mode runs before and while changing it. The line is built from what
// the process runs with, never from the posted choice, and the locked field must not say it twice.
func TestSignInTabSaysTheModeInUse(t *testing.T) {
	pub := "TASMOFLEET_PUBLIC_URL=https://tf.example"
	t.Run("oidc stored", func(t *testing.T) {
		e := sysEnvStored(t, storedOIDC(), pub)
		_, page := e.do(t, "GET", "/settings/system?tab=signin", "admin", nil)
		mode := modeCardText(t, page)
		if !strings.Contains(mode, "In use now: Single sign-on.") || !strings.Contains(page, `id="help-AUTH_MODE"`) {
			t.Errorf("the editable mode field must say the mode in use:\n%s", mode)
		}
		if strings.Contains(mode, "In use now: Local accounts") {
			t.Errorf("wrong mode named:\n%s", mode)
		}
	})
	t.Run("nothing stored is local", func(t *testing.T) {
		e, _, _, _ := sysEnv(t, true)
		_, page := e.do(t, "GET", "/settings/system?tab=signin", "admin", nil)
		if mode := modeCardText(t, page); !strings.Contains(mode, "In use now: Local accounts.") {
			t.Errorf("the default mode must be named too:\n%s", mode)
		}
	})
	t.Run("a refused save of another choice keeps the line", func(t *testing.T) {
		e := sysEnvStored(t, storedOIDC(), pub)
		// local is picked, but the save fails on another field: the card shows the choice, the line what runs.
		_, page := e.do(t, "POST", "/settings/system?tab=signin", "admin", url.Values{"csrf": {"tok"}, "v.AUTH_MODE": {"local"}, "v.BACKUP_KEEP": {"0"}})
		if !strings.Contains(page, `name="v.AUTH_MODE" value="local" checked`) {
			t.Fatalf("the refused post must show the picked card:\n%s", modeCardText(t, page))
		}
		mode := modeCardText(t, page)
		if !strings.Contains(mode, "In use now: Single sign-on.") || strings.Contains(mode, "In use now: Local accounts") {
			t.Errorf("the line followed the posted choice:\n%s", mode)
		}
	})
	t.Run("a saved mode that waits for the restart is not in use", func(t *testing.T) {
		e := sysEnvStored(t, map[string]store.SystemSetting{}, pub)
		form := url.Values{"csrf": {"tok"}, "v.AUTH_MODE": {"oidc"}, "v.OIDC_ISSUER": {"https://idp.example/"}, "v.OIDC_CLIENT_ID": {"tasmofleet"},
			"v.OIDC_CLIENT_SECRET": {"fake-new-secret-1220"}, "v.ADMIN_GROUPS": {"adm"}}
		if r, body := e.do(t, "POST", "/settings/system?tab=signin", "admin", form); r.StatusCode != 303 {
			t.Fatalf("the save must work: %d\n%s", r.StatusCode, pageText(body))
		}
		_, page := e.do(t, "GET", "/settings/system?tab=signin", "admin", nil)
		mode := modeCardText(t, page)
		if !strings.Contains(mode, "In use now: Local accounts.") || strings.Contains(mode, "In use now: Single sign-on") {
			t.Errorf("between Save and the restart the process still runs local accounts:\n%s", mode)
		}
	})
	t.Run("a stored secret that cannot be read leaves local accounts running", func(t *testing.T) {
		rows := storedOIDC()
		rows["OIDC_CLIENT_SECRET"] = store.SystemSetting{Key: "OIDC_CLIENT_SECRET", Secret: true, Unreadable: true}
		e := sysEnvStored(t, rows, pub)
		_, page := e.do(t, "GET", "/settings/system?tab=signin", "admin", nil)
		if mode := modeCardText(t, page); !strings.Contains(mode, "In use now: Local accounts.") {
			t.Errorf("single sign-on falls back to local sign-in without its secret, and the line must say so:\n%s", mode)
		}
	})
	t.Run("locked by the environment says it once", func(t *testing.T) {
		header := []string{"TASMOFLEET_AUTH_MODE=header", "TASMOFLEET_TRUSTED_PROXIES=127.0.0.1/32", "TASMOFLEET_ADMIN_GROUPS=adm"}
		oidc := []string{"TASMOFLEET_AUTH_MODE=oidc", "TASMOFLEET_PUBLIC_URL=https://tf.example", "TASMOFLEET_OIDC_ISSUER=https://idp.example/",
			"TASMOFLEET_OIDC_CLIENT_ID=tasmofleet", "TASMOFLEET_OIDC_CLIENT_SECRET=fake-env-secret-1220", "TASMOFLEET_ADMIN_GROUPS=adm"}
		for name, envv := range map[string][]string{"header": header, "local": {"TASMOFLEET_AUTH_MODE=local"}, "oidc": oidc} {
			e, _, _, _ := sysEnvWith(t, true, envv...)
			_, page := e.do(t, "GET", "/settings/system?tab=signin", "admin", nil)
			_, mode := signInCardOf(t, page, "mode")
			if strings.Contains(mode, "In use now") {
				t.Errorf("%s: the locked field must not get the line:\n%s", name, pageText(mode))
			}
		}
	})
}
