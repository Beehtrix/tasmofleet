package web

import (
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/hellwand/tasmofleet/internal/model"
	"github.com/hellwand/tasmofleet/internal/tasmota"
	"github.com/hellwand/tasmofleet/internal/web/ui"
)

// Why: a restart interrupts a device, so only admins may send it, it goes
// through the console service (policy, device lock, audit) as exactly
// "Restart 1", and nothing is sent by merely opening the confirmation page.
func TestRestartIsAdminOnlyAndSendsRestart1(t *testing.T) {
	f := &fakeCmd{reply: `{"Restart":"Restarting"}`}
	e := cmdEnv(t, f)
	if resp, _ := e.do(t, "POST", "/devices/1/restart", "operator", url.Values{}); resp.StatusCode != 403 {
		t.Fatalf("operator: status %d", resp.StatusCode)
	}
	if resp, body := e.do(t, "GET", "/devices/1/restart", "admin", nil); resp.StatusCode != 200 || !strings.Contains(body, "Restarts kitchen. It is back in about 10\u00a0seconds; relays switch off meanwhile.") {
		t.Fatalf("confirmation page must name the consequence: %d %.300s", resp.StatusCode, body)
	}
	if len(f.ran()) != 0 {
		t.Fatalf("the confirmation page sent %v", f.ran())
	}
	resp, _ := e.do(t, "POST", "/devices/1/restart", "admin", url.Values{"from": {"list"}})
	if resp.StatusCode != 303 || resp.Header.Get("Location") != "/tf/devices?ok=restarted" {
		t.Fatalf("status %d location %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	if got := f.ran(); len(got) != 1 || got[0] != "test:admin|1|Restart 1" {
		t.Fatalf("service saw %v", got)
	}
}

// Why: when the device is busy or down the admin must read why, not see a blank page.
func TestRestartFailureIsExplained(t *testing.T) {
	e := cmdEnv(t, &fakeCmd{runErr: errUnreachable()})
	resp, body := e.do(t, "POST", "/devices/1/restart", "admin", url.Values{})
	if resp.StatusCode != 502 || !strings.Contains(body, "unreachable") {
		t.Fatalf("status %d: %.200s", resp.StatusCode, body)
	}
}

// Why (N2, #1123): deleting a device decides what happens to its backups, so the delete page shows
// them (what a delete leaves as orphans and "Also delete its backups" removes) and offers that one
// choice as a box that is off, the choice that loses nothing. There is no acknowledgement: the page
// is already the second step. It is a plain form posting to the delete route with the CSRF token in
// the body, so it works without JavaScript; only admins may open it.
func TestDeletePageListsBackupsAndOffersTheOneChoice(t *testing.T) {
	e := setup(t)
	t1 := time.Date(2026, 10, 22, 9, 41, 0, 0, time.UTC)
	t0 := time.Date(2026, 10, 15, 3, 0, 0, 0, time.UTC)
	e.bk.list = []model.Backup{ // newest first, two runs of dump + snapshot
		{ID: 4, DeviceID: 1, Kind: model.BackupConfigDump, TakenAt: t1, Version: "14.2.0", Size: 4198, Trigger: model.TriggerManual},
		{ID: 3, DeviceID: 1, Kind: model.BackupSnapshot, TakenAt: t1, Size: 1000},
		{ID: 2, DeviceID: 1, Kind: model.BackupConfigDump, TakenAt: t0, Version: "14.2.0", Size: 4096, Kept: true, Trigger: model.TriggerScheduled},
		{ID: 1, DeviceID: 1, Kind: model.BackupSnapshot, TakenAt: t0, Size: 1000, Kept: true},
	}
	if resp, _ := e.do(t, "GET", "/devices/1/delete", "operator", nil); resp.StatusCode != 403 {
		t.Fatalf("operator: status %d", resp.StatusCode)
	}
	resp, body := e.do(t, "GET", "/devices/1/delete", "admin", nil)
	if resp.StatusCode != 200 {
		t.Fatalf("status %d", resp.StatusCode)
	}
	for _, want := range []string{
		"<h1>Delete kitchen?</h1>", " · ESP8266 · Tasmota 16.0.0",
		"This device still has 2 backups", "1 kept, 10.1 KiB, newest <time data-ts=\"date-time\" datetime=\"2026-10-22T09:41:00Z\">22 Oct 2026, 09:41</time>).", // every file counts: Delete removes them all
		"22 Oct 2026, 09:41", "Manual · 14.2.0 · 4.1 KiB", "Kept · Scheduled · 14.2.0 · 4.0 KiB",
		`method="post" action="/tf/devices/1/delete"`, `name="csrf"`,
		`<input type="checkbox" name="backups" value="delete" autocomplete="off">`, "Also delete its backups",
		"All 2 backups are removed.", ">Delete device</button>",
		`href="/tf/devices/1">Cancel</a>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("delete page lacks %q", want)
		}
	}
	for _, gone := range []string{`name="ack"`, "I understand", `type="radio"`, "Keep the backups", "Delete the backups too"} {
		if strings.Contains(body, gone) {
			t.Errorf("the delete page still asks %q: one choice and no acknowledgement (#1123)", gone)
		}
	}
	if strings.Contains(body, "style=") {
		t.Error("the page carries an inline style (CSP, D6)")
	}
	if resp, _ := e.do(t, "GET", "/devices/99/delete", "admin", nil); resp.StatusCode != 404 {
		t.Fatalf("unknown device: status %d", resp.StatusCode)
	}
	// A device without backups has nothing to choose: no box, and so no field that could delete a backup taken meanwhile.
	e.bk.list = nil
	_, body = e.do(t, "GET", "/devices/1/delete", "admin", nil)
	if !strings.Contains(body, "This device has no backups.") || strings.Contains(body, `name="backups"`) {
		t.Errorf("no backups:\n%s", body)
	}
	if strings.Contains(body, "is removed. This can") || strings.Contains(body, "are removed. This can") {
		t.Errorf("no backups: the page states a removal count:\n%s", body)
	}
	// A post without fields deletes the device (the backups stay: see TestDeviceDeleteKeepsBackupsUnlessTheBoxSaysDelete).
	if r, _ := e.do(t, "POST", "/devices/1/delete", "admin", url.Values{}); r.StatusCode != 303 {
		t.Fatalf("delete: status %d", r.StatusCode)
	}
}

// Why (#1106, A1-006, #1123): deleting a device keeps its backups unless the box is ticked, and the page says where to
// find them afterwards. That pointer must name the menu path a person actually sees (group and entry), or they look for
// the backups under a group that does not have them, the confusion the rename removes.
func TestDeletePageNamesWhereKeptBackupsLive(t *testing.T) {
	var where string
	for _, g := range (ui.ShellData{Backups: true}).Groups() {
		for _, it := range g.Items {
			if it.Path == "/devices/backups" {
				where = g.Label + " → " + it.Label
			}
		}
	}
	if where == "" {
		t.Fatal("the menu has no entry for /devices/backups")
	}
	e := setup(t)
	e.bk.list = []model.Backup{{ID: 1, DeviceID: 1, Kind: model.BackupConfigDump, TakenAt: time.Date(2026, 10, 15, 3, 0, 0, 0, time.UTC), Size: 10}}
	_, body := e.do(t, "GET", "/devices/1/delete", "admin", nil)
	i := strings.Index(body, "Also delete its backups")
	if i < 0 {
		t.Fatalf("the delete page offers no backups choice:\n%.1500s", body)
	}
	if !strings.Contains(body[i:], "stay under "+where+" with the device") {
		t.Errorf("the page must say that kept backups stay under %q:\n%s", where, body[i:])
	}
}

// Why (#951): the admin reads the sentence under "Also delete its backups" just before an
// irreversible delete, so it has to state the count correctly. One backup run (a dump plus its
// snapshot is ONE run, not two files) must read in the singular, several in the plural; the
// verb agrees with the count, not only the noun.
func TestDeletePageNamesASingleBackupInTheSingular(t *testing.T) {
	e := setup(t)
	t0 := time.Date(2026, 10, 15, 3, 0, 0, 0, time.UTC)
	e.bk.list = []model.Backup{ // one run: dump and snapshot taken together
		{ID: 2, DeviceID: 1, Kind: model.BackupConfigDump, TakenAt: t0, Version: "14.2.0", Size: 4096, Trigger: model.TriggerManual},
		{ID: 1, DeviceID: 1, Kind: model.BackupSnapshot, TakenAt: t0, Size: 1000},
	}
	_, body := e.do(t, "GET", "/devices/1/delete", "admin", nil)
	for _, want := range []string{"This device still has 1 backup", "The backup is removed. This can’t be undone."} {
		if !strings.Contains(body, want) {
			t.Errorf("one backup run: page lacks %q", want)
		}
	}
	for _, bad := range []string{"All 1 backup", "backups are removed"} {
		if strings.Contains(body, bad) {
			t.Errorf("one backup run: page still says %q", bad)
		}
	}
	e.bk.list = []model.Backup{
		{ID: 3, DeviceID: 1, Kind: model.BackupConfigDump, TakenAt: t0.Add(2 * time.Hour), Size: 10},
		{ID: 2, DeviceID: 1, Kind: model.BackupConfigDump, TakenAt: t0.Add(time.Hour), Size: 10},
		{ID: 1, DeviceID: 1, Kind: model.BackupConfigDump, TakenAt: t0, Size: 10},
	}
	_, body = e.do(t, "GET", "/devices/1/delete", "admin", nil)
	if !strings.Contains(body, "All 3 backups are removed. This can’t be undone.") || strings.Contains(body, "The backup is removed") {
		t.Errorf("three backup runs:\n%s", body)
	}
}

var getWithCSRF = regexp.MustCompile(`(?i)(href|action|formaction)="[^"]*[?&;]csrf=`)

// Why: a GET submit button inside a POST form would put the CSRF token into
// the URL (history, logs, Referer). No page may render one or link with a
// token (PORT.md "CSRF (must)").
func TestNoGetFallbackCarriesTheCSRFToken(t *testing.T) {
	e := cmdEnv(t, &fakeCmd{})
	for _, p := range []string{"/", "/devices", "/devices/1", "/styleguide", "/devices/1/delete", "/devices/1/restart"} {
		_, body := e.do(t, "GET", p, "admin", nil)
		if strings.Contains(body, `formmethod="get"`) {
			t.Errorf("%s: a button submits a form by GET", p)
		}
		if getWithCSRF.MatchString(body) {
			t.Errorf("%s: a URL carries csrf=", p)
		}
	}
}

// Why: "Auto" must follow the system theme without JavaScript, which needs the
// data-theme-auto marker on <html>; Sign out lives in the account menu and in the drawer.
func TestShellMarksAutoThemeAndHasAccountMenu(t *testing.T) {
	e := setup(t)
	_, body := e.do(t, "GET", "/devices", "operator", nil)
	for _, want := range []string{`<html lang="en" data-theme-auto>`, `<nav class="tb-groups" aria-label="Main">`, `<dialog id="nav-drawer" class="drawer"`, `<a class="dr-item" href="/tf/devices"`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q", want)
		}
	}
	if !regexp.MustCompile(`(?s)<div class="um-menu">.*Sign out.*</div></details>`).MatchString(body) {
		t.Error("Sign out is not inside the account menu")
	}
}

// Why (D17): the style guide shows sample data only, so it discloses nothing and is for every
// signed-in user, not only admins: everybody who uses the UI benefits from seeing its states.
func TestStyleguideIsOpenToEverySignedInUser(t *testing.T) {
	e := setup(t)
	for _, who := range []string{"operator", "admin"} {
		resp, body := e.do(t, "GET", "/styleguide", who, nil)
		if resp.StatusCode != 200 {
			t.Fatalf("%s: status %d", who, resp.StatusCode)
		}
		for _, want := range []string{"<h1>Styleguide</h1>", `id="sg-banners"`, `id="sg-buttons"`} {
			if !strings.Contains(body, want) {
				t.Errorf("%s: missing %q", who, want)
			}
		}
	}
}

func errUnreachable() error { return tasmota.ErrUnreachable }
