package web

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/hellwand/tasmofleet/internal/cmdpolicy"
	"github.com/hellwand/tasmofleet/internal/model"
	"github.com/hellwand/tasmofleet/internal/restore"
	"github.com/hellwand/tasmofleet/internal/store"
	"github.com/hellwand/tasmofleet/internal/tasmota"
	"github.com/hellwand/tasmofleet/internal/web/ui"
)

// subPageEnv has every device page: Settings, Console, Backups, Replace.
func subPageEnv(t *testing.T) (*env, *adminBackups, *replRestore) {
	t.Helper()
	ab := &adminBackups{}
	t0 := time.Date(2026, 10, 18, 10, 0, 0, 0, time.UTC)
	ab.list = []model.Backup{{ID: 4, DeviceID: 1, Kind: model.BackupConfigDump, TakenAt: t0, Version: "15.6.0", Size: 4096}}
	rr := &replRestore{}
	e := setupWith(t, func(d *Deps) {
		d.Backups, d.Restore = ab, rr
		d.Settings = &fakeSettings{values: map[string]string{"TelePeriod": "300"}}
		d.DeviceCmd = &fakeCmd{reply: `{"Status":{}}`}
	})
	return e, ab, rr
}

// Why: the same device must look the same on every tab (name, state, the device
// buttons, the tabs with Replace device, the trail), otherwise the tabs read as
// different pages and the state and the Replace tab vanish as soon as you leave
// the Overview. The tab you are on is the current one (design v2: the trail
// names the device on every tab, the tab row names the section). Delete opens its dialog (#1123); the link
// is the delete page, the target without JavaScript.
func TestDeviceHeaderIsTheSameOnEveryTab(t *testing.T) {
	e, _, _ := subPageEnv(t)
	for _, c := range []struct{ path, section string }{
		{"/devices/1", "Overview"}, {"/devices/1/settings", "Settings"}, {"/devices/1/console", "Console"}, {"/devices/1/backups", "Backups"},
	} {
		resp, body := e.do(t, "GET", c.path, "admin", nil)
		if resp.StatusCode != 200 {
			t.Fatalf("%s: %d", c.path, resp.StatusCode)
		}
		for _, want := range []string{`<h1>kitchen</h1><span class="bdg dv-st t-ok" data-state="online">`, `href="/tf/devices/1/replace">Replace device</a>`, `<nav class="utabs" aria-label="Device pages">`,
			`aria-current="page">` + c.section + `</a>`, `<span class="crumb-here" aria-current="page">kitchen</span>`, `data-dialog="dlg-restart"`, `>Back up</button>`, `href="/tf/devices/1/edit">Edit</a>`,
			`<a class="btn btn-danger" href="/tf/devices/1/delete" data-dialog="dlg-device-delete">Delete</a>`} { // #1123: opens the delete dialog; the link is the no-JS page
			if !strings.Contains(body, want) {
				t.Errorf("%s lacks %q", c.path, want)
			}
		}
		if strings.Contains(body, "<h1>Settings of") || strings.Contains(body, "<h1>Backups of") {
			t.Errorf("%s still has its own heading", c.path)
		}
	}
	// An operator keeps the name and the state but never gets the admin-only tab and buttons.
	_, op := e.do(t, "GET", "/devices/1/console", "operator", nil)
	if !strings.Contains(op, `<h1>kitchen</h1><span class="bdg dv-st`) || strings.Contains(op, "Replace device") || strings.Contains(op, ">Edit</a>") || strings.Contains(op, "/devices/1/delete") {
		t.Errorf("operator header:\n%s", op)
	}
}

// Why: design item #50. A device that never answered (or is held by a running
// operation) cannot back up; the button says so and the page gives the reason
// instead of offering something that cannot work. For a device that never answered the reason
// is its banner, said once (#1082). The Transactions card is always there so the page has the
// same shape for every device.
func TestNeverAnsweredDeviceDisablesBackupAndExplains(t *testing.T) {
	e, _, _ := subPageEnv(t)
	_, body := e.do(t, "GET", "/devices/2", "admin", nil) // attic: no health, never probed
	if bt := buttonTag(body, "Back up"); !blockedButton(bt) || describedBy(bt) != "devhd-notyet" {
		t.Errorf("Back up is not blocked with the not-answered banner as its reason: %s", bt)
	}
	for _, want := range []string{
		"This device has not answered yet",
		`<h2 id="dc-act">Activity</h2>`,
		"No state changes or jobs yet.",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, `id="devhd-why"`) {
		t.Error("the banner says it: a second line would say it twice")
	}
	_, ok := e.do(t, "GET", "/devices/1", "admin", nil)
	if strings.Contains(ok, `aria-disabled="true"`) || strings.Contains(ok, "has not answered yet") {
		t.Errorf("an online device must not be blocked:\n%s", ok)
	}
}

// Why: while an operation runs the page said "commands are paused" yet offered
// Back up now; the reason names the operation, not always "updating".
func TestBackupIsDisabledWhileAnOperationHoldsTheDevice(t *testing.T) {
	e, _, j, _ := setupOTA(t)
	j.jobs = []model.Job{{ID: 1, BatchID: 7, DeviceID: 1, Kind: model.KindBackup, Commands: model.BackupMarker, State: model.JobApplying, CreatedAt: time.Now()}}
	_, body := e.do(t, "GET", "/devices/1", "admin", nil)
	if bt := buttonTag(body, "Back up"); !blockedButton(bt) || describedBy(bt) != "devhd-why" {
		t.Errorf("Back up is not blocked with its reason as text: %s", bt)
	}
	if line := elementText(body, "devhd-why", "</p>"); !strings.Contains(line, "Unavailable while a backup of the device is running.") {
		t.Errorf("the line Back up names does not say why: %q", line)
	}
	j.jobs = []model.Job{{ID: 2, BatchID: 8, DeviceID: 1, State: model.JobUpgradeIssued, CreatedAt: time.Now()}}
	_, body = e.do(t, "GET", "/devices/1", "admin", nil)
	if line := elementText(body, "devhd-why", "</p>"); !strings.Contains(line, "Unavailable while the device is being updated.") {
		t.Errorf("update reason missing: %q", line)
	}
}

// Why: a dead end with one red line gives the user nothing to do. The page names
// the way out (retry, back to the overview) and the Settings tab stays the
// current one.
func TestSettingsUnreachableOffersAWayOut(t *testing.T) {
	e := withSettings(t, &fakeSettings{readErr: tasmota.ErrUnreachable})
	// The tab itself comes at once (#308) and keeps the Settings tab current; the failure is in the part it fetches.
	if _, tab := e.do(t, "GET", "/devices/1/settings", "admin", nil); !strings.Contains(tab, `aria-current="page">Settings</a>`) {
		t.Errorf("the Settings tab is not the current one:\n%s", shortDump(tab))
	}
	resp, body := e.do(t, "GET", "/devices/1/settings/form", "admin", nil)
	if resp.StatusCode != 502 {
		t.Fatalf("status %d", resp.StatusCode)
	}
	for _, want := range []string{`class="devform devform-msg" aria-labelledby="rd-h" role="alert"`, "The device is unreachable.", `>Try again</a>`, `>Back to the overview</a>`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q:\n%s", want, shortDump(body))
		}
	}
	if strings.Contains(body, `<p class="error"`) {
		t.Error("the failure is one bare red line again")
	}
}

// Why: the current tab of an unavailable page was drawn in the disabled grey, so
// the tab you are on looked inactive. The tab row (ui.Tabs) draws a tab as disabled only when it
// is not the one you are on, whatever reason the page gives (the old CSS rule that undid it for the
// pre-v2 .tabs went with that layer, #1069).
func TestCurrentTabIsNeverDrawnDisabled(t *testing.T) {
	var b strings.Builder
	err := ui.Tabs("Device", []ui.Tab{
		{Label: "Overview", Href: "/d", Current: true, Reason: "The device is offline"},
		{Label: "Console", Href: "/d/console", Reason: "The device is offline"},
	}).Render(context.Background(), &b)
	if err != nil {
		t.Fatal(err)
	}
	cur := regexp.MustCompile(`<a [^>]*aria-current="page"[^>]*>Overview`).FindString(b.String())
	if cur == "" || strings.Contains(cur, "aria-disabled") {
		t.Errorf("the current tab is not a plain link: %s", b.String())
	}
	if !strings.Contains(b.String(), `<span class="utab" aria-disabled="true" title="The device is offline">Console</span>`) {
		t.Errorf("a tab that is not current and unavailable is not drawn disabled: %s", b.String())
	}
}

// Why: a failed probe was bold red text without the Refresh identity button, and
// a good one replaced the button and left the rows stale. The whole card comes
// back: the button stays, the sentence is not a Go error chain. (Edit lives in
// the device header since design v2.)
func TestProbeAnswersWithTheWholeIdentityCard(t *testing.T) {
	e := setup(t)
	e.pr.err = tasmota.ErrTimeout
	_, body := e.do(t, "POST", "/devices/1/probe", "admin", url.Values{"csrf": {"tok"}}, "HX-Request", "true")
	for _, want := range []string{`<section id="identity"`, `role="alert"><span class="banner-dot" aria-hidden="true"></span><div class="banner-text">Identity not refreshed. The device took too long`, `>Refresh identity</button>`} {
		if !strings.Contains(body, want) {
			t.Errorf("failed probe lacks %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, "Probe failed") || strings.Contains(body, "tasmota:") {
		t.Errorf("a Go error chain reached the page:\n%s", body)
	}
	e.pr.err = nil
	e.inv.devs[1] = model.Device{ID: 1, Name: "kitchen", Address: "10.0.0.1", MAC: "aa:bb:cc:dd:ee:ff", Identity: model.Identity{Family: model.ChipESP32, Version: "16.1.0", Variant: "tasmota32"}}
	_, body = e.do(t, "POST", "/devices/1/probe", "admin", url.Values{"csrf": {"tok"}}, "HX-Request", "true")
	for _, want := range []string{`role="status"><span class="banner-dot" aria-hidden="true"></span><div class="banner-text">Identity refreshed.</div>`, "aa:bb:cc:dd:ee:ff", "16.1.0", `>Refresh identity</button>`} {
		if !strings.Contains(body, want) {
			t.Errorf("refreshed card lacks %q:\n%s", want, body)
		}
	}
}

// Why (#104): "Refresh identity" swaps only the identity card, so the header (name, address, chip,
// firmware) and the breadcrumb kept the old name until a reload. A good refresh now carries them
// out of band, from the same stored device the card shows; a failed one changes nothing.
func TestProbeUpdatesTheHeaderAndBreadcrumbWithTheCard(t *testing.T) {
	e := setup(t)
	e.inv.devs[1] = model.Device{ID: 1, Name: "Irrigation Led Ring", Address: "10.0.0.1", MAC: "aa:bb:cc:dd:ee:ff", Identity: model.Identity{Family: model.ChipESP32, Version: "16.1.0", Variant: "tasmota32"}}
	_, body := e.do(t, "POST", "/devices/1/probe", "admin", url.Values{"csrf": {"tok"}}, "HX-Request", "true")
	for _, want := range []string{`id="devhd" hx-swap-oob="true"`, `<h1>Irrigation Led Ring</h1>`, `<nav class="crumbs" id="crumbs" aria-label="Breadcrumb" hx-swap-oob="true">`, `<span class="crumb-here" aria-current="page">Irrigation Led Ring</span>`, `<span class="ph-title" id="ph-title" hx-swap-oob="true">Devices</span>`, `<title>Irrigation Led Ring - TasmoFleet</title>`} {
		if !strings.Contains(body, want) {
			t.Errorf("refreshed response lacks %q:\n%s", want, body)
		}
	}
	e.pr.err = tasmota.ErrTimeout
	_, body = e.do(t, "POST", "/devices/1/probe", "admin", url.Values{"csrf": {"tok"}}, "HX-Request", "true")
	if strings.Contains(body, "hx-swap-oob") {
		t.Errorf("a failed refresh must swap only the card:\n%s", body)
	}
}

// Why (#110): the Restart confirmation names the device ("Restart <name>?") and the offline
// banner is part of the same header; after a refresh that renamed the device both kept the old
// text until a reload, so the dialog asked about a device that no longer had that name.
func TestProbeUpdatesTheRestartDialogAndOfflineBannerToo(t *testing.T) {
	for _, tc := range []struct {
		name   string
		health model.Health
		banner bool
	}{
		{"online", model.Health{DeviceID: 1, State: model.HealthOnline, LastSeen: time.Now()}, false},
		{"offline", model.Health{DeviceID: 1, State: model.HealthOffline, LastSeen: time.Now()}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := setupWith(t, func(d *Deps) {
				d.Health.(fakeHealth)[1] = tc.health
				d.DeviceCmd = &fakeCmd{}
			})
			e.inv.devs[1] = model.Device{ID: 1, Name: "Irrigation Led Ring", Address: "10.0.0.1", MAC: "aa:bb:cc:dd:ee:ff", Identity: model.Identity{Family: model.ChipESP32, Version: "16.1.0", Variant: "tasmota32"}}
			_, body := e.do(t, "POST", "/devices/1/probe", "admin", url.Values{"csrf": {"tok"}}, "HX-Request", "true")
			// htmx reads a bare hx-swap-oob attribute as an innerHTML swap: it needs the value "true"
			if !regexp.MustCompile(`<dialog id="dlg-restart"[^>]*hx-swap-oob="true"`).MatchString(body) {
				t.Fatalf("no out-of-band restart dialog:\n%s", body)
			}
			if want := `<h2 id="dlg-restart-h">Restart Irrigation Led Ring?</h2>`; !strings.Contains(body, want) {
				t.Errorf("lacks %q:\n%s", want, body)
			}
			if got := strings.Contains(body, `id="devhd-off"`); got != tc.banner {
				t.Errorf("offline banner swapped = %v, want %v", got, tc.banner)
			}
		})
	}
}

// refusedRefresh stands for app.RefreshRefusedError: the web layer knows it only by its method.
type refusedRefresh struct{}

func (refusedRefresh) Error() string { return "identity refresh refused: internal detail" }
func (refusedRefresh) Refusal() string {
	return "The device at this address reports MAC de:ad:be:ef:00:01, not the MAC stored."
}

// Why (#65): when another device answers at the stored address, the device page must say so in
// plain words (not "an answer that did not fit"), so the admin fixes the address or replaces the
// device. The refresh carries who asked: only a person's refresh may bind a MAC.
func TestProbeShowsARefusedRefreshAndPassesTheActor(t *testing.T) {
	e := setup(t)
	e.pr.err = fmt.Errorf("wrapped: %w", refusedRefresh{})
	_, body := e.do(t, "POST", "/devices/1/probe", "admin", url.Values{"csrf": {"tok"}}, "HX-Request", "true")
	if want := "Identity not refreshed. The device at this address reports MAC de:ad:be:ef:00:01, not the MAC stored."; !strings.Contains(body, want) {
		t.Errorf("refused refresh lacks %q:\n%s", want, body)
	}
	if strings.Contains(body, "internal detail") {
		t.Error("the Go error reached the page")
	}
	if len(e.pr.actors) != 1 || e.pr.actors[0] == "" {
		t.Fatalf("actors %q: the refresh must name who asked", e.pr.actors)
	}
}

// keptTopic stands for app.TopicKeptError: the web layer knows it only by its Notice method.
type keptTopic struct{}

func (keptTopic) Error() string { return "topic not changed: internal detail" }
func (keptTopic) Notice() string {
	return "The device reports the MQTT topic taken-topic, which another device already has."
}

// Why (#111): a refresh that could not make the topic follow the device (another device has it)
// is still a refresh, but the admin must see why MQTT stays disconnected, on the page.
func TestProbeShowsATopicThatCouldNotFollowTheDevice(t *testing.T) {
	e := setup(t)
	e.inv.devs[1] = model.Device{ID: 1, Name: "kitchen", Address: "10.0.0.1", MAC: "aa:bb:cc:dd:ee:ff"}
	e.pr.err = fmt.Errorf("wrapped: %w", keptTopic{})
	_, body := e.do(t, "POST", "/devices/1/probe", "admin", url.Values{"csrf": {"tok"}}, "HX-Request", "true")
	if want := "Identity refreshed. The device reports the MQTT topic taken-topic, which another device already has."; !strings.Contains(body, want) {
		t.Errorf("lacks %q:\n%s", want, body)
	}
	if strings.Contains(body, "internal detail") || strings.Contains(body, "Identity not refreshed") {
		t.Error("a kept topic was shown as a failed refresh")
	}
}

// Why: with no backup the compare and "changes since" controls have nothing to
// work on, and the empty state must say where the action that fills it is: the header's Back up, the only one
// on the tab since #1124 (a second button for the same action on the page was noise).
func TestEmptyBackupsTabOffersTheActionNotTheControls(t *testing.T) {
	e := setup(t)
	_, body := e.do(t, "GET", "/devices/1/backups", "admin", nil)
	for _, want := range []string{"No backups yet", "Use Back up above to get a restore point", `<input type="hidden" name="from" value="tab">`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, ">Back up now<") {
		t.Errorf("the empty state has a Back up now of its own:\n%s", body)
	}
	for _, bad := range []string{">Compare</button>", "Prune now", "Delete selected"} {
		if strings.Contains(body, bad) {
			t.Errorf("%q is offered without a backup", bad)
		}
	}
	// A device that cannot answer gets no "Back up now" at all: the empty state says why nothing can be taken (#1072).
	_, nb := e.do(t, "GET", "/devices/2/backups", "admin", nil)
	if strings.Contains(nb, ">Back up now<") || !strings.Contains(nb, "<h2>Can’t back up yet</h2>") || !strings.Contains(nb, "<p>The device has not answered yet. It can be backed up once it answers again.") {
		t.Errorf("never-answered device: %s", sliceBetween(nb, `class="uempty"`, "</div></div>"))
	}
}

// Why (#601, review of #668): the empty Backups tab said "Scheduled backups run every night at 03:00",
// true for one schedule only (and the default is manual only). It names the schedule the device is
// backed up on, or says that there is none, so nobody waits for a backup that never comes.
func TestEmptyBackupsTabNamesTheSchedule(t *testing.T) {
	_, body := setup(t).do(t, "GET", "/devices/1/backups", "admin", nil)
	if !strings.Contains(body, "Scheduled backups are off.") || strings.Contains(body, "every night") {
		t.Errorf("without a schedule the tab must say so:\n%s", body)
	}
	e, _, _, _ := sysEnvFull(t, true, nil, "TASMOFLEET_BACKUP_DAYS=mon,wed", "TASMOFLEET_BACKUP_TIME=04:30")
	_, body = e.do(t, "GET", "/devices/1/backups", "admin", nil)
	if want := "Scheduled backups run Mon, Wed at 04:30 once the device answers."; !strings.Contains(body, want) {
		t.Errorf("lacks %q:\n%s", want, body)
	}
}

// Why: Back up now on the empty tab reloads the page to show the new backup; a
// failure stays under the button in a sentence.
func TestBackupFromTheEmptyTab(t *testing.T) {
	e := setup(t)
	resp, _ := e.do(t, "POST", "/devices/1/backup", "admin", url.Values{"csrf": {"tok"}, "from": {"tab"}}, "HX-Request", "true")
	if resp.Header.Get("HX-Redirect") != "/tf/devices/1/backups?ok=backed-up&parts=dmp&via=http" {
		t.Fatalf("redirect %q", resp.Header.Get("HX-Redirect"))
	}
	_, page := e.do(t, "GET", "/devices/1/backups?ok=backed-up&parts=dmp&via=http", "admin", nil)
	if !strings.Contains(page, "Backup taken over HTTP (config).") {
		t.Errorf("no confirmation after the reload:\n%s", page)
	}
	e2 := setup(t)
	e2.bk.failErr = tasmota.ErrUnreachable
	resp, body := e2.do(t, "POST", "/devices/1/backup", "admin", url.Values{"csrf": {"tok"}, "from": {"tab"}}, "HX-Request", "true")
	if resp.Header.Get("HX-Redirect") != "" || !strings.Contains(body, "Backup failed. The device did not answer.") || strings.Contains(body, "tasmota:") {
		t.Errorf("failure: %s", body)
	}
}

// Why: the confirmation dialog of the newest backup carries the danger callout the
// prune page uses for the same case, in sentence case (not all-caps body text).
// Restore and Replace name an unchecked chip family as a warning: the user may
// still go ahead, so red would be the wrong tone.
func TestOverridableRisksAreWarningsNotErrors(t *testing.T) {
	e, _, rs := newDiffEnv(t)
	rs.assess = restore.Assessment{Family: true, Detail: "the chip family of the backup could not be checked (no decoded backup)"}
	_, body := e.do(t, "GET", "/backups/1/restore", "admin", nil)
	if !hasBanner(body, "t-warn", "The chip family of the backup could not be checked") {
		t.Errorf("restore confirm:\n%s", body)
	}
	if hasBanner(body, "t-danger", "The chip family") {
		t.Error("an overridable risk is drawn as an error")
	}
	e2, _, rr := newAdminEnv(t)
	rr.preview.Detail = "the chip family of the backup could not be checked (no decoded backup)"
	rr.preview.Family = true
	_, body = e2.do(t, "GET", "/devices/1/replace/preview?address=10.0.0.9", "admin", nil)
	if !hasBanner(body, "t-warn", "The chip family of the backup could not be checked") || hasBanner(body, "t-danger", "The chip family") {
		t.Errorf("replace confirm:\n%s", body)
	}
}

// hasBanner reports whether the page has a banner of the tone whose text starts with text.
func hasBanner(body, tone, text string) bool {
	for _, part := range strings.Split(body, `<div class="banner `+tone+`"`)[1:] {
		end := strings.Index(part, "</div>")
		if end < 0 {
			continue
		}
		if i := strings.Index(part, `<div class="banner-text">`); i >= 0 && i < end && strings.HasPrefix(strings.TrimSpace(part[i+len(`<div class="banner-text">`):]), text) {
			return true
		}
	}
	return false
}

// Why: "Replace is refused while it still answers" stood on the page twice, once as
// a standing warning and once as the refusal with the same message. The tab now names it only
// as the refusal, as an alert.
func TestReplaceRefusalDoesNotRepeatTheStandingWarning(t *testing.T) {
	e, _, rr := newAdminEnv(t)
	rr.prevErr = restore.ErrOldReachable
	_, body := e.do(t, "GET", "/devices/1/replace/preview?address=10.0.0.9", "admin", nil)
	if n := strings.Count(body, "still answers"); n != 1 {
		t.Errorf("the message appears %d times, want once:\n%s", n, body)
	}
	if !hasBanner(body, "t-danger", "The old device still answers at its address.") || !strings.Contains(body, `role="alert"`) {
		t.Errorf("the refusal is not shown as the error:\n%s", body)
	}
}

// Why (#1093): a restart switches the relays off and the device is gone for a few seconds, so its confirmation is a
// destructive one: danger-solid like the dialog it is the twin of, never the blue of a harmless action.
func TestRestartConfirmIsADangerButton(t *testing.T) {
	e := cmdEnv(t, &fakeCmd{})
	_, restart := e.do(t, "GET", "/devices/1/restart", "admin", nil)
	if !strings.Contains(restart, `<button type="submit" class="btn btn-danger-solid">Restart device</button>`) {
		t.Errorf("restart:\n%s", restart)
	}
	_, del := e.do(t, "GET", "/devices/1/delete", "admin", nil)
	if !strings.Contains(del, `<button type="submit" class="btn btn-danger-solid dd-go">Delete device</button>`) {
		t.Errorf("delete lost its danger tone:\n%s", del)
	}
}

// Why: on a phone the secondary cells of a table have no labels, so "Before" and "After" were
// two unlabelled values under the setting name. The drift tab (design v2, P3) keeps its header
// row above the values and scrolls sideways on a phone; the comparison (P10) is the prototype's
// grid, whose header row names Older and Newer at every width; the replace preview names every
// value in its row.
func TestComparisonCellsKeepTheirPhoneLabels(t *testing.T) {
	e, _, _ := newDiffEnv(t)
	driftMu.Lock()
	clear(driftLast)
	driftMu.Unlock()
	_, body := e.do(t, "GET", "/devices/1/drift", "admin", nil)
	if !strings.Contains(body, `<div class="devdrift-row devdrift-head"><span>Setting</span><span>In last backup</span><span>Live on the device</span></div>`) || !strings.Contains(body, `class="devdrift-scroll"`) {
		t.Errorf("drift lost its header row or its sideways scroll:\n%s", body)
	}
	_, cmp := e.do(t, "GET", "/devices/1/backups/diff?a=3&b=6", "admin", nil)
	if !strings.Contains(cmp, `<div class="diff-grid diff-headrow"><span>Setting</span><span>Older · <time data-ts="date-time" datetime="`) ||
		!strings.Contains(cmp, `">18 Oct 2026, 10:00</time></span><span>Newer · <time data-ts="date-time" datetime="`) || !strings.Contains(cmp, `">18 Oct 2026, 11:00</time></span></div>`) {
		t.Errorf("the comparison lost its column heads:\n%s", cmp)
	}
	e2, _, _ := newAdminEnv(t)
	_, body = e2.do(t, "GET", "/devices/1/replace/preview?address=10.0.0.9", "admin", nil)
	for _, want := range []string{`<div class="rp-kv"><span>Hostname</span>`, `<div class="rp-skip"><span>MAC address</span>`} {
		if !strings.Contains(body, want) {
			t.Errorf("the replace preview lacks %q:\n%s", want, body)
		}
	}
	css, err := os.ReadFile("static/app.css")
	if err != nil || !strings.Contains(string(css), "table.dense td.s.lab[data-label]::before") {
		t.Error("no phone rule shows the label of td.s.lab")
	}
}

// Why: a backup's label ("before replace") belongs in its row's Details fold, not crammed into
// the date or the one detail line; restore jobs show their state as the badge every other state uses, not plain text.
func TestBackupsTabHasNoteColumnAndRestoreBadge(t *testing.T) {
	e, bk, rs := newDiffEnv(t)
	bk.list[0].Note = "replacement hardware, before replace"
	rs.jobs = map[store.RestoreID]restore.Job{1: {ID: 1, DeviceID: 1, State: store.RestoreDone, Actor: "admin", CreatedAt: time.Now()}}
	_, body := e.do(t, "GET", "/devices/1/backups", "admin", nil)
	for _, want := range []string{`<div class="bk-more-body"><p>Replacement hardware, before replace.</p>`, `<span class="bk-detail">4.0 KiB · Tasmota 15.6.0</span>`, `<span class="bdg t-ok">Succeeded</span>`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q:\n%s", want, body)
		}
	}
}

// Why (#994): the answer to Retry (cooldown, failed backup, API off, needs an MQTT password) is swapped into
// #backup-status. At the end of the tab, after a long list and "Recent restores", it landed off-screen and nobody
// saw why the click did nothing. It sits directly under the bar above the list, and the swap scrolls the container
// into view. Since #1124 the bar has no Back up now: Retry is the only poster, so an empty tab (no failure, no
// run) has no status element at all.
func TestBackupStatusFollowsTheBar(t *testing.T) {
	e, _, rs := newDiffEnv(t)
	rs.jobs = map[store.RestoreID]restore.Job{1: {ID: 1, DeviceID: 1, State: store.RestoreDone, Actor: "admin", CreatedAt: time.Now()}}
	_, body := e.do(t, "GET", "/devices/1/backups", "admin", nil)
	if n := strings.Count(body, `id="backup-status"`); n != 1 {
		t.Fatalf("%d status elements, want 1:\n%s", n, body)
	}
	bar, status := strings.Index(body, `class="bk-bar"`), strings.Index(body, `id="backup-status"`)
	list, jobs := strings.Index(body, `id="bk-sel"`), strings.Index(body, "Recent restores")
	if bar < 0 || list < 0 || jobs < 0 {
		t.Fatalf("the tab lost a part (bar %d, list %d, restores %d):\n%s", bar, list, jobs, body)
	}
	if status < bar || status > list || status > jobs {
		t.Errorf("the status (at %d) must follow the bar (%d) and come before the list (%d) and Recent restores (%d)", status, bar, list, jobs)
	}
	if !strings.Contains(body, `hx-swap="innerHTML show:#backup-status:bottom"`) {
		t.Error("the answer is not scrolled into view after the swap (hx-swap lacks show:#backup-status:bottom)")
	}

	_, empty := setup(t).do(t, "GET", "/devices/1/backups", "admin", nil)
	if strings.Contains(empty, `id="backup-status"`) {
		t.Error("an empty tab has nothing that posts to the status element")
	}
}

// Why (#1121): a Status 11 reply was one 700 px wrapped line nobody could read. A JSON reply is indented, and the
// panel keeps it collapsible with a native details element (no script: it works with JavaScript off): the first line
// is the summary, the rest the body. It starts open so the answer is seen at once. A reply that is not JSON, or that
// has one line, is shown as it is, and device output stays escaped text either way.
func TestConsoleJSONReplyIsIndentedAndCollapsible(t *testing.T) {
	e := cmdEnv(t, &fakeCmd{reply: `{"StatusSTS":{"Uptime":"1T00:00:00","Wifi":{"RSSI":62}}}`})
	_, body := e.do(t, "POST", "/devices/1/console", "admin", url.Values{"csrf": {"tok"}, "command": {"Status 11"}})
	want := `<details class="console-reply" open><summary>{</summary><span class="console-reply-body">` +
		"  &#34;StatusSTS&#34;: {\n    &#34;Uptime&#34;: &#34;1T00:00:00&#34;,\n    &#34;Wifi&#34;: {\n      &#34;RSSI&#34;: 62\n    }\n  }\n}</span></details>"
	if !strings.Contains(strings.NewReplacer("> <", "><", "> </", "></", "<wbr>", "").Replace(body), want) {
		t.Errorf("the reply is not an open details with an indented body:\n%s", body)
	}

	e = cmdEnv(t, &fakeCmd{reply: `not json <b>bold</b>`})
	_, body = e.do(t, "POST", "/devices/1/console", "admin", url.Values{"csrf": {"tok"}, "command": {"Status 11"}})
	if strings.Contains(body, `class="console-reply"`) || strings.Contains(body, "<b>bold") || !strings.Contains(body, "not json &lt;b&gt;bold&lt;/b&gt;") {
		t.Errorf("a reply that is not JSON is shown as it is, escaped, with no details:\n%s", body)
	}
	e = cmdEnv(t, &fakeCmd{reply: `{}`})
	_, body = e.do(t, "POST", "/devices/1/console", "admin", url.Values{"csrf": {"tok"}, "command": {"Status 11"}})
	if strings.Contains(body, `class="console-reply"`) {
		t.Errorf("a one-line reply has nothing to collapse:\n%s", body)
	}
}

// Why (security check on #1121): json.Indent writes a newline and two blanks per open level for every value, so its
// output grows with the size of the reply times its nesting depth. A reply under the size cap made of deep [[[...]]]
// blocks (36 KB, 9000 deep) became 324 MB of page. A reply whose indented form could pass 1 MiB is shown compact, as
// before #1121, so the page stays near the size of the reply; a normal Tasmota reply (depth 3) is still indented.
func TestPrettyJSONOfADeeplyNestedReplyStaysSmall(t *testing.T) {
	block := strings.Repeat("[", 2000) + strings.Repeat("]", 2000)
	raw := "[" + block + "," + block + "]"
	if got := prettyJSON(cmdpolicy.ScrubReply([]byte(raw))); len(got) > 4*len(raw) {
		t.Errorf("a %d byte reply nested 2001 deep became %d bytes of page", len(raw), len(got))
	}
	normal := `{"StatusSTS":{"Uptime":"1T00:00:00","Wifi":{"RSSI":62,"SSId":"x"}}}`
	if got := prettyJSON(cmdpolicy.ScrubReply([]byte(normal))); !strings.Contains(got, "\n      \"RSSI\": 62") {
		t.Errorf("a normal reply is no longer indented: %q", got)
	}
	// A bracket inside a string is no nesting, also after an escaped quote: such a reply stays indented.
	str := `{"A":"` + strings.Repeat("[", 2500) + `\"` + strings.Repeat("[", 2500) + `","B":1}`
	if got := prettyJSON([]byte(str)); !strings.Contains(got, "\n  \"B\": 1") {
		t.Errorf("brackets inside a string were counted as nesting: %.80q", got)
	}
}

// Why (#1121): "Power TOGGLE" flips a relay with one click and the reply, {"POWER":"ON"}, never said which relay or
// what state the person now has. The console says it in a plain line under the reply. The rule is about the reply,
// not the command: any reply that holds nothing but relay states (POWER is relay 1, POWERn relay n) gets the line, and
// a reply that merely contains a POWER somewhere deeper (Status 11) gets none, as does an error. A state that is not ON
// or OFF (a custom state text) is not guessed at.
func TestConsolePowerReplyNamesTheRelayState(t *testing.T) {
	for _, c := range []struct{ name, reply, want, not string }{
		{"relay 1", `{"POWER":"ON"}`, "Relay 1 is now on", ""},
		{"relay 2", `{"POWER2":"OFF"}`, "Relay 2 is now off", ""},
		{"several relays", `{"POWER1":"ON","POWER2":"OFF"}`, "Relay 1 is now on", "Relay 2 is now on"},
		{"nested in a status", `{"StatusSTS":{"POWER":"ON"}}`, "", "is now"},
		{"a custom state text", `{"POWER":"Open"}`, "", "is now"},
		{"mixed with other keys", `{"POWER":"ON","Heap":24}`, "", "is now"},
	} {
		e := cmdEnv(t, &fakeCmd{reply: c.reply})
		_, body := e.do(t, "POST", "/devices/1/console", "admin", url.Values{"csrf": {"tok"}, "command": {"Power TOGGLE"}})
		if c.want != "" && !strings.Contains(body, c.want) {
			t.Errorf("%s: %q missing:\n%s", c.name, c.want, body)
		}
		if c.not != "" && strings.Contains(body, c.not) {
			t.Errorf("%s: %q must not be there:\n%s", c.name, c.not, body)
		}
	}
	e := cmdEnv(t, &fakeCmd{reply: `{"POWER":"ON"}`, runErr: errors.New("timeout")})
	_, body := e.do(t, "POST", "/devices/1/console", "admin", url.Values{"csrf": {"tok"}, "command": {"Power TOGGLE"}})
	if strings.Contains(body, "is now") {
		t.Errorf("a failed command has no reply and no echo:\n%s", body)
	}
}

// Why: the reply of a device is mostly one long JSON line without spaces. It must wrap inside the
// console (QA: it ran past the pane edge and was cut off, on a phone worse), keeping its spacing;
// it must not scroll the page or hide the end of the line. In the v2 console it is the reply line
// after the command just sent.
func TestConsoleReplyWrapsInsidePanel(t *testing.T) {
	e := cmdEnv(t, &fakeCmd{reply: `{"StatusFWR":{"Version":"16.1.0(release-tasmota)"}}`})
	_, body := e.do(t, "POST", "/devices/1/console", "admin", url.Values{"csrf": {"tok"}, "command": {"Status 2"}})
	if !strings.Contains(body, `class="console-line is-reply" data-visual-mask="console-reply"`) || !strings.Contains(body, `&#34;Version&#34;: &#34;16.1.0(release-tasmota)&#34;`) {
		t.Errorf("console:\n%s", body)
	}
	css, err := os.ReadFile("static/app.css")
	if err != nil || !strings.Contains(string(css), ".console-line.is-reply .console-text {\n  white-space: pre-wrap;\n  word-break: normal;\n  overflow-wrap: anywhere;") {
		t.Error("the reply line no longer wraps inside the panel")
	}
}
