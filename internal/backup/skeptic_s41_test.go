package backup

import (
	"strings"
	"testing"
)

// Why: the drift view must show a changed timer time and a changed configured Sleep (#1414). The
// bare leaf names Time, Sleep and SleepMode used to be dropped everywhere, which hid both; the
// live clock and the live Sleep readings stay hidden by their Status7/Status11 prefixes.
func TestSkepticS41TimerTimeDrift(t *testing.T) {
	old := []byte(`{"Timers":{"Timers1":{"Timer1":{"Time":"06:00"}}},"Status1":{"StatusPRM":{"Sleep":50}}}`)
	live := []byte(`{"Timers":{"Timers1":{"Timer1":{"Time":"07:00"}}},"Status1":{"StatusPRM":{"Sleep":250}}}`)
	changes, err := snapshotDrift(old, live)
	if err != nil {
		t.Fatal(err)
	}
	got := fmtChanges(changes)
	for _, want := range []string{"Timers.Timers1.Timer1.Time|\"06:00\"|\"07:00\"", "Status1.StatusPRM.Sleep|50|250"} {
		if !strings.Contains(got, want) {
			t.Errorf("drift rows %q lack %q", got, want)
		}
	}
}

// Why: Status7 carries the device clock and Status11 the live Sleep readings; they change every
// second and must not show as drift now that Time and Sleep are no longer hidden by name alone.
func TestSnapshotDriftKeepsLiveClockAndSleepReadingsHidden(t *testing.T) {
	old := []byte(`{"Status7":{"StatusTIM":{"Local":"a","Time":"1"}},"Status11":{"StatusSTS":{"Time":"1","Sleep":50,"SleepMode":"Dynamic"}}}`)
	live := []byte(`{"Status7":{"StatusTIM":{"Local":"b","Time":"2"}},"Status11":{"StatusSTS":{"Time":"2","Sleep":9,"SleepMode":"Normal"}}}`)
	changes, err := snapshotDrift(old, live)
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 0 {
		t.Errorf("live readings leaked into drift: %q", fmtChanges(changes))
	}
}
