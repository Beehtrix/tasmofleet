package health

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/hellwand/tasmofleet/internal/model"
	"github.com/hellwand/tasmofleet/internal/mqttbus"
	"github.com/hellwand/tasmofleet/internal/store"
	"github.com/hellwand/tasmofleet/internal/tasmota"
)

// fakeStability keeps what the tracker stores.
type fakeStability struct {
	mu      sync.Mutex
	boots   []model.DeviceBoot
	samples []model.WifiSample
}

func (f *fakeStability) AppendBoot(_ context.Context, b model.DeviceBoot) error {
	f.mu.Lock()
	f.boots = append(f.boots, b)
	f.mu.Unlock()
	return nil
}
func (f *fakeStability) ListBoots(_ context.Context, id model.DeviceID, limit int) ([]model.DeviceBoot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []model.DeviceBoot
	for i := len(f.boots) - 1; i >= 0; i-- {
		if f.boots[i].DeviceID == id && (limit <= 0 || len(out) < limit) {
			out = append(out, f.boots[i])
		}
	}
	return out, nil
}
func (f *fakeStability) BootsSince(context.Context, time.Time) (map[model.DeviceID][]model.DeviceBoot, error) {
	return nil, nil
}
func (f *fakeStability) AppendWifiSample(_ context.Context, s model.WifiSample) error {
	f.mu.Lock()
	f.samples = append(f.samples, s)
	f.mu.Unlock()
	return nil
}
func (f *fakeStability) WifiSamplesSince(context.Context, time.Time) (map[model.DeviceID][]model.WifiSample, error) {
	return nil, nil
}
func (f *fakeStability) PruneWifiSamples(context.Context, time.Time) (int64, error) { return 0, nil }
func (f *fakeStability) all() []model.DeviceBoot {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]model.DeviceBoot(nil), f.boots...)
}

var _ store.StabilityStore = (*fakeStability)(nil)

// stabilityDevice answers Status 11 with the given uptime and Status 1 with a restart reason.
type stabilityDevice struct {
	mu        sync.Mutex
	uptime    int
	bootCount int
	reason    string
	signal    int
	links     int
	status1   int // Status 1 requests
}

func (d *stabilityDevice) handler(_, cmnd string) (json.RawMessage, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	switch cmnd {
	case "Status 1":
		d.status1++
		return json.RawMessage(fmt.Sprintf(`{"StatusPRM":{"RestartReason":%q,"BootCount":%d}}`, d.reason, d.bootCount)), nil
	default:
		return json.RawMessage(fmt.Sprintf(`{"StatusSTS":{"UptimeSec":%d,"Wifi":{"RSSI":50,"Signal":%d,"LinkCount":%d,"Downtime":"0T00:03:41"},"POWER":"ON"}}`, d.uptime, d.signal, d.links)), nil
	}
}

func (d *stabilityDevice) set(f func(*stabilityDevice)) {
	d.mu.Lock()
	f(d)
	d.mu.Unlock()
}

func stabilityHarness(t *testing.T, withBus bool, dev model.Device) (*harness, *stabilityDevice, *fakeStability) {
	t.Helper()
	h := newHarness(t, withBus, Options{}, dev)
	fs := &fakeStability{}
	h.svc.d.Stability = fs
	sd := &stabilityDevice{uptime: 7200, bootCount: 41, reason: "Software/System restart", signal: -60, links: 1}
	h.cl.set(sd.handler)
	return h, sd, fs
}

// Why: an HTTP-only device has no INFO3. A restart shows only as an uptime that fell between two
// polls, and then the reason must be read once with Status 1 (never Status 0) and stored with how
// long the device had been up before.
func TestHTTPOnlyRestartIsDetectedFromAnUptimeDrop(t *testing.T) {
	h, sd, fs := stabilityHarness(t, false, httpDev(1))
	h.svc.reload(h.ctx, h.clk.Now())
	h.step() // first reading: baseline
	h.step() // runs the baseline Status 1
	if got := fs.all(); len(got) != 1 || got[0].BootCount != 41 {
		t.Fatalf("baseline: %+v, want the current boot recorded once", got)
	}
	sd.set(func(d *stabilityDevice) { d.uptime, d.bootCount, d.reason = 20, 42, "Exception" })
	h.advance(6 * time.Minute)
	h.step() // poll sees the drop
	h.step() // Status 1
	got := fs.all()
	if len(got) != 2 {
		t.Fatalf("restarts stored: %+v, want baseline + the new one", got)
	}
	b := got[1]
	if b.Reason != "Exception" || b.BootCount != 42 || b.UptimeBefore != 7200*time.Second {
		t.Fatalf("restart = %+v, want Exception, BootCount 42, 2 h before", b)
	}
	if want := h.clk.Now().Add(-20 * time.Second); !b.At.Equal(want) {
		t.Fatalf("restart time %v, want now - uptime = %v", b.At, want)
	}
}

// Why: a poll and an MQTT STATE of the same moment can arrive a few seconds out of order; that must
// not look like a restart, or every device would log a phantom restart per poll.
func TestSmallUptimeJitterIsNoRestart(t *testing.T) {
	h, sd, fs := stabilityHarness(t, false, httpDev(1))
	h.svc.reload(h.ctx, h.clk.Now())
	h.step()
	h.step()
	n := sd.status1
	sd.set(func(d *stabilityDevice) { d.uptime = 7195 })
	h.advance(6 * time.Minute)
	h.step()
	h.step()
	if sd.status1 != n || len(fs.all()) != 1 {
		t.Fatalf("Status 1 sent %d times (was %d), %d restarts stored: a 5 s step back is not a restart", sd.status1, n, len(fs.all()))
	}
}

// Why: once the baseline is stored, a TasmoFleet restart must not read Status 1 of the whole fleet
// again or store a second row for a boot it already knows.
func TestBaselineIsNotRepeatedAfterATasmoFleetRestart(t *testing.T) {
	h, sd, fs := stabilityHarness(t, false, httpDev(1))
	_ = fs.AppendBoot(h.ctx, model.DeviceBoot{DeviceID: 1, At: h.clk.Now().Add(-time.Hour), BootCount: 41})
	h.svc.reload(h.ctx, h.clk.Now())
	h.step()
	h.step()
	if sd.status1 != 0 || len(fs.all()) != 1 {
		t.Fatalf("Status 1 sent %d times, %d rows: a stored restart makes the baseline unnecessary", sd.status1, len(fs.all()))
	}
}

// Why: with MQTT the device announces its restart itself, with the reason: INFO3 must be stored with
// the BootCount and the uptime the device had before, without any command to the device.
func TestInfo3IsStoredAsARestart(t *testing.T) {
	h, sd, fs := stabilityHarness(t, true, mqttDev(1, "plug"))
	h.listen()
	h.bus.emit(mqttbus.KindState, "plug", "STATE", `{"UptimeSec":900,"Wifi":{"Signal":-60}}`, false)
	h.bus.emit(mqttbus.KindInfo, "plug", "INFO3", `{"Info3":{"RestartReason":"Hardware Watchdog","BootCount":7}}`, false)
	// the worker goroutine is not running in the harness: run the queued write
	for len(h.svc.work) > 0 {
		(<-h.svc.work)()
	}
	got := fs.all()
	if len(got) != 1 || got[0].Reason != "Hardware Watchdog" || got[0].BootCount != 7 || got[0].UptimeBefore != 900*time.Second {
		t.Fatalf("restarts = %+v", got)
	}
	// The uptime that follows is a new run, not a "drop" that needs a Status 1.
	h.bus.emit(mqttbus.KindState, "plug", "STATE", `{"UptimeSec":3,"Wifi":{"Signal":-60}}`, false)
	h.step()
	if sd.status1 != 0 {
		t.Fatalf("Status 1 sent %d times after INFO3", sd.status1)
	}
}

// Why: a retained INFO3 is the last boot message the broker kept, not a restart now; counting it at
// every TasmoFleet start would add one restart per device per start. But every live one is a restart:
// Tasmota raises BootCount only after 10 s of uptime, so a fast boot loop repeats the BootCount, and
// dropping repeats would hide exactly the worst loops.
func TestRetainedInfo3IsIgnoredAndEveryLiveOneIsARestart(t *testing.T) {
	h, _, fs := stabilityHarness(t, true, mqttDev(1, "plug"))
	h.listen()
	h.bus.emit(mqttbus.KindInfo, "plug", "INFO3", `{"Info3":{"RestartReason":"Exception","BootCount":7}}`, true)
	h.bus.emit(mqttbus.KindInfo, "plug", "INFO3", `{"Info3":{"RestartReason":"Exception","BootCount":7}}`, false)
	h.bus.emit(mqttbus.KindInfo, "plug", "INFO3", `{"Info3":{"RestartReason":"Exception","BootCount":7}}`, false)
	for len(h.svc.work) > 0 {
		(<-h.svc.work)()
	}
	if got := fs.all(); len(got) != 2 {
		t.Fatalf("%d restarts stored, want 2 (retained ignored, the two live ones with the same BootCount both count)", len(got))
	}
}

// Why: after a crash Tasmota sends RestartReason as the crash dump, an object (support_crash_recorder.ino).
// A parser that expects a string drops the whole message, and the crash is exactly the restart to see.
func TestInfo3AfterACrashCarriesAnObjectAsReason(t *testing.T) {
	h, _, fs := stabilityHarness(t, true, mqttDev(1, "plug"))
	h.listen()
	h.bus.emit(mqttbus.KindInfo, "plug", "INFO3", `{"Info3":{"RestartReason":{"Exception":28,"Reason":"Exception","EPC":["4010f4f3","00000000","00000000"],"EXCVADDR":"00000000","DEPC":"00000000"},"BootCount":12}}`, false)
	h.bus.emit(mqttbus.KindInfo, "plug", "INFO3", `{"Info3":{"RestartReason":{"Exception":0,"Reason":"Software Watchdog","EPC":["00000000"]},"BootCount":13}}`, false)
	for len(h.svc.work) > 0 {
		(<-h.svc.work)()
	}
	got := fs.all()
	if len(got) != 2 || got[0].Reason != "Exception" || got[0].BootCount != 12 || got[1].Reason != "Software Watchdog" {
		t.Fatalf("restarts %+v, want the Reason of each crash dump", got)
	}
}

// Why: an update restarts the device through the minimal image and a retry restarts it again; those
// restarts must be stored as expected so they do not make a boot loop. Whether TasmoFleet works on
// the device is the app's knowledge, so the tracker asks.
func TestRestartsDuringATasmoFleetOperationAreStoredAsExpected(t *testing.T) {
	h, _, fs := stabilityHarness(t, true, mqttDev(1, "plug"))
	working := true
	h.svc.d.Expected = func(model.DeviceID) bool { return working }
	h.listen()
	drain := func() {
		for len(h.svc.work) > 0 {
			(<-h.svc.work)()
		}
	}
	h.bus.emit(mqttbus.KindInfo, "plug", "INFO3", `{"Info3":{"RestartReason":"Software/System restart","BootCount":7}}`, false)
	drain()
	working = false
	h.bus.emit(mqttbus.KindInfo, "plug", "INFO3", `{"Info3":{"RestartReason":"Exception","BootCount":8}}`, false)
	drain()
	got := fs.all()
	if len(got) != 2 || !got[0].Expected || got[1].Expected {
		t.Fatalf("restarts %+v, want the first expected and the second not", got)
	}
}

// Why: a restart seen twice (the device's INFO3 and the uptime drop of the next reading) is one
// restart; but two restarts a minute apart with the same BootCount are two.
func TestInfo3AndTheUptimeDropOfTheSameRestartAreOne(t *testing.T) {
	h, sd, fs := stabilityHarness(t, true, mqttDev(1, "plug"))
	h.listen()
	h.bus.emit(mqttbus.KindState, "plug", "STATE", `{"UptimeSec":4000,"Wifi":{"Signal":-60}}`, false)
	// the STATE of the new run arrives before the INFO3 of the same boot
	h.bus.emit(mqttbus.KindState, "plug", "STATE", `{"UptimeSec":5,"Wifi":{"Signal":-60}}`, false)
	h.bus.emit(mqttbus.KindInfo, "plug", "INFO3", `{"Info3":{"RestartReason":"Exception","BootCount":7}}`, false)
	h.step()
	h.step()
	for len(h.svc.work) > 0 {
		(<-h.svc.work)()
	}
	if got := fs.all(); len(got) != 1 || got[0].Reason != "Exception" {
		t.Fatalf("restarts %+v, want the one from INFO3", got)
	}
	_ = sd
}

// Why: a failing Status 1 (minimal firmware, a device that is not reachable over HTTP) must not be
// retried for ever; each device would be asked every five minutes.
func TestFailedRestartReadsAreGivenUp(t *testing.T) {
	h, sd, _ := stabilityHarness(t, false, httpDev(1))
	calls := 0
	h.cl.set(func(a, c string) (json.RawMessage, error) {
		if c == "Status 1" {
			calls++
			return nil, errDown
		}
		return sd.handler(a, c)
	})
	h.svc.reload(h.ctx, h.clk.Now())
	for i := 0; i < 12; i++ {
		h.step()
		h.advance(6 * time.Minute)
	}
	if calls != bootCheckTries {
		t.Fatalf("Status 1 attempted %d times, want %d", calls, bootCheckTries)
	}
}

// Why: the Wi-Fi history is hourly; polling every five minutes must still give one sample per hour
// and none for a device that is offline.
func TestWifiIsSampledOncePerHour(t *testing.T) {
	h, _, fs := stabilityHarness(t, false, httpDev(1))
	h.clk.now = time.Date(2026, 10, 18, 12, 10, 0, 0, time.UTC)
	h.svc.reload(h.ctx, h.clk.Now())
	for i := 0; i < 13; i++ { // 65 minutes in 5 minute steps
		h.step()
		h.advance(5 * time.Minute)
	}
	fs.mu.Lock()
	defer fs.mu.Unlock()
	if len(fs.samples) != 2 || fs.samples[0].DBm != -60 || !fs.samples[0].At.Equal(time.Date(2026, 10, 18, 12, 0, 0, 0, time.UTC)) {
		t.Fatalf("samples %+v, want two on the hours 12:00 and 13:00", fs.samples)
	}
}

// Why: LinkCount and Downtime are what tells a weak link from a good one; they must reach Health.
func TestLinkCountAndDowntimeReachHealth(t *testing.T) {
	h, sd, _ := stabilityHarness(t, false, httpDev(1))
	sd.set(func(d *stabilityDevice) { d.links = 15 })
	h.svc.reload(h.ctx, h.clk.Now())
	h.step()
	g := h.svc.Get(1)
	if g.LinkCount != 15 || g.SignalDBm != -60 || g.WifiDowntime != 3*time.Minute+41*time.Second {
		t.Fatalf("health: links %d signal %d downtime %v", g.LinkCount, g.SignalDBm, g.WifiDowntime)
	}
}

func TestParseDowntime(t *testing.T) {
	for in, want := range map[string]time.Duration{"0T00:03:41": 221 * time.Second, "2T01:00:00": 49 * time.Hour} {
		if got, ok := parseDowntime(in); !ok || got != want {
			t.Errorf("%q -> %v %v, want %v", in, got, ok, want)
		}
	}
	for _, bad := range []string{"", "00:03:41", "xT00:00:00", "0T00:00", "0T0a:00:00"} {
		if _, ok := parseDowntime(bad); ok {
			t.Errorf("%q parsed", bad)
		}
	}
}

// Why: Wifi.Downtime comes from the device's own payload; a day count or clock field big enough to overflow
// time.Duration must be refused like any other malformed value, not stored as a wrapped (even negative) duration (#1365).
func TestParseDowntimeOverflow(t *testing.T) {
	for _, in := range []string{"9999999999T00:00:00", "0T9999999999999:00:00", "0T00:9999999999999:00", "0T00:00:9999999999999", "0T24:00:00", "0T00:60:00", "0T00:00:60", "100001T00:00:00"} {
		if got, ok := parseDowntime(in); ok {
			t.Errorf("%q -> %v ok=true, want rejected", in, got)
		}
	}
	// The bounds are inclusive: the largest accepted value must come back exact, not wrapped or truncated.
	want := 100000*24*time.Hour + 23*time.Hour + 59*time.Minute + 59*time.Second
	if got, ok := parseDowntime("100000T23:59:59"); !ok || got != want {
		t.Errorf("largest accepted value -> %v %v, want %v true", got, ok, want)
	}
}

// Why: two restarts with no reading between them (a boot loop faster than the telemetry period) must
// not both claim the uptime of the run before the first one; the second one's is unknown.
func TestUptimeBeforeIsNotReusedForTheNextRestart(t *testing.T) {
	h, _, fs := stabilityHarness(t, true, mqttDev(1, "plug"))
	h.listen()
	h.bus.emit(mqttbus.KindState, "plug", "STATE", `{"UptimeSec":4000,"Wifi":{"Signal":-60}}`, false)
	h.bus.emit(mqttbus.KindInfo, "plug", "INFO3", `{"Info3":{"RestartReason":"Exception","BootCount":7}}`, false)
	h.bus.emit(mqttbus.KindInfo, "plug", "INFO3", `{"Info3":{"RestartReason":"Exception","BootCount":8}}`, false)
	for len(h.svc.work) > 0 {
		(<-h.svc.work)()
	}
	got := fs.all()
	if len(got) != 2 || got[0].UptimeBefore != 4000*time.Second || got[1].UptimeBefore != 0 {
		t.Fatalf("restarts %+v, want 4000 s then unknown", got)
	}
}

// Why (#839): the restart check's Status 1 goes through Reads, the router, which asks a device on TasmoFleet's broker
// over MQTT. A web password the device refuses only stops reads over HTTP: if a refused HTTP poll between two tries of
// the check stopped the check as well, the restart would lose its reason, although MQTT can read it.
func TestARefusedWebPasswordDoesNotStopTheRestartCheckThroughTheRouter(t *testing.T) {
	h, _, fs := stabilityHarness(t, true, mqttDev(1, "plug"))
	failAll(h, tasmota.ErrAuth) // the stored web password is stale: HTTP refuses every request
	var mu sync.Mutex
	tries := 0
	reads := &fakeClient{t: t, handler: func(_, c string) (json.RawMessage, error) {
		mu.Lock()
		defer mu.Unlock()
		if tries++; tries < bootCheckTries {
			return nil, tasmota.ErrTimeout // unanswered: the check is tried again later
		}
		return json.RawMessage(`{"StatusPRM":{"RestartReason":"Power On","BootCount":5}}`), nil
	}}
	h.svc.d.Reads = reads
	h.listen()
	h.bus.emit(mqttbus.KindState, "plug", "STATE", `{"UptimeSec":7200,"Wifi":{"Signal":-60}}`, false)
	h.step() // the check's first try
	h.advance(h.svc.StaleAfter() + time.Minute)
	h.step() // its second try; the telemetry is silent now
	h.step() // so an HTTP poll keeps the device fresh, and its password is refused
	h.svc.mu.Lock()
	refused := h.svc.devs[1].authFailed
	h.svc.mu.Unlock()
	if !refused {
		t.Fatal("precondition: the device's web password was not refused")
	}
	h.advance(bootCheckRetry + time.Minute)
	h.step() // the last try is due
	if got := reads.commands(); len(got) != bootCheckTries {
		t.Fatalf("asked through the router: %v, want the restart check's Status 1 %d times", got, bootCheckTries)
	}
	if got := fs.all(); len(got) != 1 || got[0].Reason != "Power On" || got[0].BootCount != 5 {
		t.Fatalf("restarts stored: %+v, want the one read through the router", got)
	}
}
