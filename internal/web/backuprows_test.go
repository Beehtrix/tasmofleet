package web

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/hellwand/tasmofleet/internal/backup"
	"github.com/hellwand/tasmofleet/internal/model"
)

// rowsOf cuts the Backups tab into the HTML of its rows, in page order (newest first).
func rowsOf(body string) []string {
	parts := strings.Split(body, `<div class="bk-row`)
	rows := parts[1:]
	for i := range rows {
		rows[i] = `<div class="bk-row` + rows[i]
	}
	if n := len(rows); n > 0 {
		if end := strings.Index(rows[n-1], "</section>"); end >= 0 {
			rows[n-1] = rows[n-1][:end]
		}
	}
	return rows
}

// outsideMenu is a row without its row menu.
func outsideMenu(row string) string {
	i := strings.Index(row, `<details class="rowmenu`)
	if i < 0 {
		return row
	}
	j := strings.Index(row[i:], "</details>")
	return row[:i] + row[i+j+len("</details>"):]
}

// Why (#1124, A3-024): four equally heavy buttons per row (Keep, Download, Restore, a red Delete) doubled the row
// height on a phone and put the one destructive action on every row. A row shows the two actions people use,
// Download and Restore…, and the two that change what the retention does to the backup or remove it sit in a row
// menu, the way the device list does it. The file name is of no use as a line of its own: it is the text of the
// Download link in the row's fold, and the Back up action lives in the header only.
func TestBackupRowShowsTwoActionsAndARowMenu(t *testing.T) {
	e, ab, _ := newAdminEnv(t)
	ab.list[0].Path = "backups/kitchen-aabbcc000001/2026-10-18T11-00-00Z-config.dmp"
	ab.list[0].Trigger = model.TriggerManual
	_, body := e.do(t, "GET", "/devices/1/backups", "admin", nil)
	row := rowOf(t, body, 4)

	plain := outsideMenu(row)
	if n := strings.Count(plain, `class="btn`); n != 2 {
		t.Errorf("a row has %d buttons outside its menu, want 2 (Download, Restore…):\n%s", n, plain)
	}
	for _, want := range []string{">Download</a>", ">Restore…</a>"} {
		if !strings.Contains(plain, want) {
			t.Errorf("visible action %q missing:\n%s", want, plain)
		}
	}
	if strings.Contains(plain, "bk-del") || strings.Contains(plain, "bk-keep") || strings.Contains(plain, ">Keep<") {
		t.Errorf("Keep and Delete must not be visible buttons:\n%s", plain)
	}

	if n := strings.Count(row, `<details class="rowmenu umenu"`); n != 1 {
		t.Fatalf("a row has %d row menus, want 1:\n%s", n, row)
	}
	menu := row[strings.Index(row, `<details class="rowmenu umenu"`):]
	menu = menu[:strings.Index(menu, "</details>")]
	for _, want := range []string{
		`form="bk-keep"`, `formaction="/tf/backups/4/keep"`, `name="kept" value="1"`, ">Keep forever<", // the toggle keeps the bk-keep form
		`data-dialog="dlg-bkdel"`, `data-dlg-action="/tf/backups/4/delete"`, "bk-del", ">Delete…<", // the delete dialog opener keeps its attributes
	} {
		if !strings.Contains(menu, want) {
			t.Errorf("the row menu lacks %q:\n%s", want, menu)
		}
	}
	if strings.Index(menu, ">Keep forever<") > strings.Index(menu, "<hr>") || strings.Index(menu, "<hr>") > strings.Index(menu, ">Delete…<") {
		t.Errorf("Delete… must come after a rule, below Keep forever:\n%s", menu)
	}

	// the detail line is size, firmware, trigger; the file name only names the Download link inside the fold
	if !strings.Contains(row, `class="bk-detail">4.0 KiB · Tasmota 15.6.0 · Manual<`) {
		t.Errorf("detail line:\n%s", row)
	}
	name := "2026-10-18T11-00-00Z-config.dmp"
	if strings.Contains(row, "bk-file") || strings.Count(row, name) != 1 || !strings.Contains(row, `href="/tf/backups/4">`+name+"</a>") {
		t.Errorf("the file name must appear once, as the Download link's text in the fold:\n%s", row)
	}
	// Why: the fold's summary is the row's whole text block (date, then detail line), so it is one 44 px target on a
	// phone; a summary with only the detail line is an 18 px strip the WCAG/HIG target rule fails.
	sum := row[strings.Index(row, "<summary>"):strings.Index(row, "</summary>")]
	if !strings.Contains(sum, `class="bk-title"`) || strings.Index(sum, `class="bk-title"`) > strings.Index(sum, `class="bk-detail"`) {
		t.Errorf("the Details summary must hold the date line above the detail line:\n%s", sum)
	}
	if strings.Contains(body, ">Back up now<") || !strings.Contains(body, `id="bk-now"`) {
		t.Errorf("the tab has no Back up now of its own, but keeps the bk-now form Retry posts:\n%s", body)
	}

	// an operator may keep a backup (it deletes nothing) but has no Delete and no Download
	_, op := e.do(t, "GET", "/devices/1/backups", "operator", nil)
	opRow := rowOf(t, op, 4)
	if !strings.Contains(opRow, ">Keep forever<") || strings.Contains(opRow, "dlg-bkdel") || strings.Contains(opRow, name) {
		t.Errorf("operator row:\n%s", opRow)
	}
}

// Why (#1124): a kept backup says so on the row, and its menu item releases it. The item names what it does ("Stop
// keeping forever"), not a toggle state.
func TestKeptBackupShowsKeptAndTheMenuReleasesIt(t *testing.T) {
	e, ab, _ := newAdminEnv(t)
	ab.list[1].Kept = true
	_, body := e.do(t, "GET", "/devices/1/backups", "admin", nil)
	row := rowOf(t, body, 1)
	for _, want := range []string{`<span class="bdg t-accent">Kept</span>`, `formaction="/tf/backups/1/keep" name="kept" value="0"`, ">Stop keeping forever<"} {
		if !strings.Contains(row, want) {
			t.Errorf("kept row lacks %q:\n%s", want, row)
		}
	}
	if strings.Contains(row, ">Keep forever<") {
		t.Errorf("a kept row offers to keep it again:\n%s", row)
	}
}

// Why (#1196, #1124): Retry on every failed attempt let a person retry a failure a newer backup had already
// answered, and a list of failures each with a button looked like a list of open problems. Retry belongs to the
// device's latest attempt only; an older failure is history: muted, labelled Superseded, its reason still readable.
func TestOnlyTheLatestFailedAttemptOffersRetry(t *testing.T) {
	const newerReason, olderReason, midReason = "HTTP 401: the web password was refused", "the device did not answer", "the device was busy"
	retries := func(body string) (int, int) { // the number of Retry buttons and the index of the row that has one
		n, at := 0, -1
		for i, row := range rowsOf(body) {
			if strings.Contains(row, ">Retry</button>") {
				n++
				at = i
			}
		}
		return n, at
	}
	t.Run("a failure behind a good backup is superseded, the newest failure keeps Retry", func(t *testing.T) {
		e, k, _ := newAdminEnv(t)
		t0 := k.list[1].TakenAt
		k.attempts = []model.BackupAttempt{
			{At: t0.Add(2 * time.Hour), Trigger: model.TriggerManual, Reason: newerReason},
			{At: t0.Add(30 * time.Minute), Trigger: model.TriggerScheduled, Reason: olderReason},
		}
		_, body := e.do(t, "GET", "/devices/1/backups", "admin", nil)
		rows := rowsOf(body) // newest failure, run 4, older failure, run 1
		if len(rows) != 4 {
			t.Fatalf("%d rows:\n%s", len(rows), body)
		}
		if n, at := retries(body); n != 1 || at != 0 {
			t.Errorf("%d Retry buttons, at row %d; want exactly one, on the newest failure", n, at)
		}
		if strings.Contains(rows[0], "Superseded") || !strings.Contains(rows[0], newerReason) {
			t.Errorf("the latest failure:\n%s", rows[0])
		}
		old := rows[2]
		if !strings.Contains(old, ">Superseded<") || !strings.Contains(old, "is-superseded") || !strings.Contains(old, olderReason) || strings.Contains(old, "Retry") {
			t.Errorf("the failure behind a newer backup must be a muted Superseded entry with its reason and no Retry:\n%s", old)
		}
	})
	t.Run("of two failures in a row only the newer is the latest", func(t *testing.T) {
		e, k, _ := newAdminEnv(t)
		t0 := k.list[0].TakenAt
		k.attempts = []model.BackupAttempt{
			{At: t0.Add(3 * time.Hour), Reason: newerReason},
			{At: t0.Add(2 * time.Hour), Reason: midReason},
		}
		_, body := e.do(t, "GET", "/devices/1/backups", "admin", nil)
		rows := rowsOf(body)
		if n, at := retries(body); n != 1 || at != 0 {
			t.Errorf("%d Retry buttons, at row %d; want one, on the newest", n, at)
		}
		if !strings.Contains(rows[1], ">Superseded<") || !strings.Contains(rows[1], midReason) {
			t.Errorf("the older of two failures in a row:\n%s", rows[1])
		}
	})
	t.Run("a good run at the same second as a failure is the newer one", func(t *testing.T) {
		e, k, _ := newAdminEnv(t)
		k.attempts = []model.BackupAttempt{{At: k.list[0].TakenAt, Reason: olderReason}}
		_, body := e.do(t, "GET", "/devices/1/backups", "admin", nil)
		if n, _ := retries(body); n != 0 || !strings.Contains(body, ">Superseded<") {
			t.Errorf("%d Retry buttons; a failure that is not on top of the list must be Superseded", n)
		}
	})
	t.Run("deleting the newer backup makes the failure the latest again", func(t *testing.T) {
		e, k, _ := newAdminEnv(t)
		t0 := k.list[1].TakenAt
		k.attempts = []model.BackupAttempt{{At: t0.Add(30 * time.Minute), Reason: olderReason}}
		_, body := e.do(t, "GET", "/devices/1/backups", "admin", nil)
		if n, _ := retries(body); n != 0 {
			t.Fatalf("a failure behind a run offers Retry")
		}
		k.list = k.list[1:] // the newer run is gone
		_, body = e.do(t, "GET", "/devices/1/backups", "admin", nil)
		if n, at := retries(body); n != 1 || at != 0 || strings.Contains(body, "Superseded") {
			t.Errorf("the state follows what is stored: %d Retry, row %d", n, at)
		}
	})
	t.Run("the marking follows the row order, not the attempts' own order", func(t *testing.T) {
		// A failure is superseded when anything newer sits above it in the merged list: another failure counts too.
		// (linkPasswordForm still links the MQTT password form from every failure since the last good backup, superseded
		// or not: the link belongs to the reason, which stays readable. Retry is the only thing that goes.)
		rows := withAttempts([]backupRow{{ID: 1, Taken: time.Unix(100, 0)}}, []model.BackupAttempt{{At: time.Unix(300, 0)}, {At: time.Unix(200, 0)}})
		if !rows[0].Failed || rows[0].Superseded || !rows[1].Failed || !rows[1].Superseded || rows[2].Failed || rows[2].Superseded {
			t.Errorf("rows %+v", rows)
		}
	})
}

// Why (#1124, A3-023): the same "settings only: firmware older than 14.6.0 has no file access" on every row hid the one
// row that differed. The badge appears only on a run that lacks the files its device's other backups have, and
// stays away when all of them are settings only (nothing differs then, so it would be the same noise again).
func TestSettingsOnlyBadgeOnlyWhenItDiffers(t *testing.T) {
	archiveOf := func(id model.BackupID) filesAnswer {
		return withArchive(id+1, []backup.ManifestFile{mf("/a.be", 10, "aa")})
	}
	t.Run("an older run without files among runs with files", func(t *testing.T) {
		list := []model.Backup{
			archive(6, t0.Add(2*time.Hour)), dump(5, t0.Add(2*time.Hour), ""),
			dump(1, t0, backup.NoteFilesPrefix+"firmware older than 14.6.0"),
		}
		e, _ := filesEnv(t, list, map[model.BackupID]filesAnswer{5: archiveOf(5), 1: {rf: backup.RunFiles{Note: "firmware older than 14.6.0"}}})
		_, body := e.do(t, "GET", "/devices/1/backups", "admin", nil)
		if newest := rowOf(t, body, 5); strings.Contains(newest, "Settings only") {
			t.Errorf("a run with files is not settings only:\n%s", newest)
		}
		old := rowOf(t, body, 1)
		if !strings.Contains(old, `>Settings only</span>`) || !strings.Contains(old, "firmware older than 14.6.0 has no file access") {
			t.Errorf("the run without files carries the badge, and the reason stays in its fold:\n%s", old)
		}
	})
	t.Run("every run is settings only", func(t *testing.T) {
		list := []model.Backup{
			dump(3, t0.Add(time.Hour), backup.NoteFilesPrefix+"firmware older than 14.6.0"),
			dump(1, t0, backup.NoteFilesPrefix+"firmware older than 14.6.0"),
		}
		note := backup.RunFiles{Note: "firmware older than 14.6.0"}
		e, _ := filesEnv(t, list, map[model.BackupID]filesAnswer{3: {rf: note}, 1: {rf: note}})
		_, body := e.do(t, "GET", "/devices/1/backups", "admin", nil)
		if strings.Contains(body, ">Settings only<") {
			t.Errorf("nothing differs, so no row says Settings only:\n%s", body)
		}
		if !strings.Contains(rowOf(t, body, 3), "has no file access") {
			t.Errorf("the reason is still on the row, in its fold")
		}
	})
}

// Why (#1197): a run whose files could not be taken looked as complete as one that has them: its only trace was a
// sentence inside the Details fold. The reporter saw a newest backup without files and nothing that said so. A partial
// run now says it on the row (a warning badge and its reason), once; a device that cannot give files at all (no file
// system, a firmware too old) is settings only, which is its norm, and stays quiet.
func TestAPartialRunShowsPartialAndItsReasonOnTheRow(t *testing.T) {
	const slow = "the device took too long to answer"
	list := []model.Backup{
		dump(5, t0.Add(2*time.Hour), "Nightly; "+backup.NoteFilesPrefix+slow),
		dump(3, t0.Add(time.Hour), backup.NoteFilesPrefix+"no filesystem"),
		dump(1, t0, backup.NoteFilesPrefix+"firmware older than 14.6.0"),
	}
	e, _ := filesEnv(t, list, map[model.BackupID]filesAnswer{
		5: {rf: backup.RunFiles{Note: slow}},
		3: {rf: backup.RunFiles{Note: "no filesystem"}},
		1: {rf: backup.RunFiles{Note: "firmware older than 14.6.0"}},
	})
	_, body := e.do(t, "GET", "/devices/1/backups", "admin", nil)
	partial := rowOf(t, body, 5)
	if !strings.Contains(partial, `>Partial</span>`) {
		t.Errorf("a run without its files carries the Partial badge:\n%s", partial)
	}
	reason := regexp.MustCompile(`(?s)<div class="bk-reason[^"]*">(.*?)</div>`).FindStringSubmatch(partial)
	if reason == nil || !strings.Contains(reason[1], "Files not backed up: "+slow) {
		t.Errorf("the reason sits on the row itself, not only in the fold:\n%s", partial)
	}
	if n := strings.Count(partial, slow); n != 1 {
		t.Errorf("the reason is said %d times, want once (it leaves the fold):\n%s", n, partial)
	}
	for id, why := range map[int]string{3: "no filesystem", 1: "firmware older than 14.6.0"} {
		row := rowOf(t, body, id)
		if strings.Contains(row, "Partial") || strings.Contains(row, `bk-reason`) {
			t.Errorf("a settings-only run (%s) is the device's norm, not partial:\n%s", why, row)
		}
		if !strings.Contains(row, "has no file access") && !strings.Contains(row, "this build has no filesystem") {
			t.Errorf("a settings-only run keeps its reason in the fold:\n%s", row)
		}
	}
}

// Why (#1197): a partial backup is fixed by what the person does next, so the newest partial row says where to go: the
// device's MQTT password form where only a usable MQTT password lets MQTT carry the files (the same live rule as for a
// failed backup, #997), the device's Edit page otherwise. An older partial run is history and a viewer who may not open
// the form gets no link to it.
func TestThePartialRowNamesTheNextStepOnlyOnTheNewestRunForAnAdmin(t *testing.T) {
	list := []model.Backup{
		dump(5, t0.Add(2*time.Hour), backup.NoteFilesPrefix+"the device did not answer"),
		dump(3, t0.Add(time.Hour), backup.NoteFilesPrefix+"the device did not answer"),
	}
	answers := map[model.BackupID]filesAnswer{5: {rf: backup.RunFiles{Note: "the device did not answer"}}, 3: {rf: backup.RunFiles{Note: "the device did not answer"}}}
	run := func(role string, facts fakeFacts) (newest, older string) {
		fb := &filesBackups{fakeBackups: &fakeBackups{list: list, data: []byte("TAR")}, runs: answers}
		e := setupWith(t, func(d *Deps) { d.Backups = fb; d.Transport = facts })
		_, body := e.do(t, "GET", "/devices/1/backups", role, nil)
		return rowOf(t, body, 5), rowOf(t, body, 3)
	}
	const edit = `href="/tf/devices/1/edit"`
	t.Run("admin, MQTT password usable", func(t *testing.T) {
		newest, older := run("admin", needsPWFacts())
		if !strings.Contains(newest, edit) || !strings.Contains(newest, ">Edit device<") || strings.Contains(newest, "Set MQTT password") {
			t.Errorf("the newest partial row links the Edit page:\n%s", newest)
		}
		if strings.Contains(older, edit) {
			t.Errorf("an older partial run is history and has no next step:\n%s", older)
		}
	})
	t.Run("admin, MQTT password missing", func(t *testing.T) {
		newest, _ := run("admin", needsPWFacts(1))
		if !strings.Contains(newest, edit) || !strings.Contains(newest, "Set MQTT password") {
			t.Errorf("where only an MQTT password lets MQTT carry the files the row links the password form:\n%s", newest)
		}
	})
	t.Run("operator", func(t *testing.T) {
		newest, _ := run("operator", needsPWFacts(1))
		if strings.Contains(newest, edit) || !strings.Contains(newest, ">Partial</span>") {
			t.Errorf("the Edit page is admin only: no link, but the badge and reason stay:\n%s", newest)
		}
	})
}

// Why (#1124): the Backups tab no longer has a Back up button of its own, so the answer to the header's Back up
// (ok=backup-taken) has to show on this tab too. backupsNotice replaced the flash the page had already worded and
// knew only the tab's own key, so the answer was lost.
func TestHeaderBackUpAnswerShowsOnTheBackupsTab(t *testing.T) {
	e, _, _ := newAdminEnv(t)
	_, body := e.do(t, "GET", "/devices/1/backups?ok=backup-taken&parts=config&via=mqtt", "admin", nil)
	if text := shownText(body); !strings.Contains(text, "Backup taken over MQTT") {
		t.Errorf("the header Back up's answer is not on the tab:\n%s", text)
	}
}
