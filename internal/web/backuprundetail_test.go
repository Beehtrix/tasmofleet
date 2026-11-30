package web

import (
	"strings"
	"testing"

	"github.com/hellwand/tasmofleet/internal/backup"
	"github.com/hellwand/tasmofleet/internal/model"
)

func TestRunDetailIsOneShortLineAndTheNotesGoToTheFold(t *testing.T) {
	// Why (#324, #1124): the run's dump note ends with "files not backed up: ..." as data; the row words that reason
	// once, in its fold, not as the raw sentence next to its own wording. The detail line itself is only size,
	// firmware and trigger, so a row stays one line and a person compares dates, not a system sentence.
	r := backupRun{Backup: model.Backup{Version: "16.0.0", Size: 4096, Trigger: model.TriggerManual, Note: "Nightly; " + backup.NoteFilesPrefix + "no filesystem"}, Gaps: "Rule1, Timers"}
	if got := runDetail(r); got != "4.0 KiB · Tasmota 16.0.0 · Manual" {
		t.Errorf("detail %q", got)
	}
	notes := strings.Join(runNotes(r), " | ")
	if strings.Count(notes, "no filesystem") != 1 || strings.Contains(notes, "files not backed up") || !strings.Contains(notes, "Nightly") || !strings.Contains(notes, "Incomplete snapshot, missing Rule1, Timers.") {
		t.Errorf("notes %q", notes)
	}
}

// Why (#887): a failed attempt shows the device's free heap and uptime read after the failure, so a repeat of
// the failure can be judged from its own row (a low heap, a long uptime: a restart helps). The heap is labelled
// as read afterwards: the transfer had freed its buffer by then. An attempt without them reads as before.
func TestAttemptDetailShowsTheEvidenceOfTheFailure(t *testing.T) {
	a := model.BackupAttempt{Trigger: model.TriggerScheduled, Version: "16.0.0", HeapKB: 17, UptimeSec: 10*24*3600 + 3*3600}
	got := attemptDetail(a)
	if !strings.Contains(got, "free heap afterwards 17 kB") || !strings.Contains(got, "up 10d 3h") || !strings.Contains(got, "Tasmota 16.0.0") {
		t.Errorf("detail %q", got)
	}
	a.HeapKB, a.UptimeSec = 0, 0
	if got := attemptDetail(a); strings.Contains(got, "heap") || strings.Contains(got, "up ") || !strings.HasSuffix(got, "Tasmota 16.0.0") {
		t.Errorf("without evidence: %q", got)
	}
}
