package web

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hellwand/tasmofleet/internal/discovery"
	"github.com/hellwand/tasmofleet/internal/importer"
	"github.com/hellwand/tasmofleet/internal/inventory"
	"github.com/hellwand/tasmofleet/internal/model"
	"github.com/hellwand/tasmofleet/internal/sysconfig"
	"github.com/hellwand/tasmofleet/internal/tasmota"
)

// The "Add devices" pages (manual form, discovery, import) show what went wrong
// at the input it is about, in a sentence, and never offer an action that
// cannot work (QA v0.9.0, package D).

// Why: a Go error chain ("tasmota: address outside device networks: 8.8.8.8")
// is useless to the person adding a device. The sentence belongs under the
// Address field, and "Add without probing" must not be offered: the inventory
// refuses an address outside the device networks anyway, so that path cannot work.
func TestManualAddOutsideNetworkExplainsAtAddressAndOffersNoSkip(t *testing.T) {
	e := setup(t)
	e.pr.err = fmt.Errorf("probe: %w: 8.8.8.8", tasmota.ErrForbiddenAddr)
	r, body := e.do(t, "POST", "/devices/new", "admin", url.Values{"address": {"8.8.8.8"}})
	if r.StatusCode != 422 {
		t.Fatalf("status %d", r.StatusCode)
	}
	if !strings.Contains(body, `id="err-address"`) || !strings.Contains(body, "That address is outside the configured device networks.") {
		t.Errorf("the sentence is not under the Address field: %s", body)
	}
	if tag := inputTag(t, body, "address"); !strings.Contains(tag, `aria-invalid="true"`) {
		t.Errorf("Address is not marked invalid: %s", tag)
	}
	for _, raw := range []string{"tasmota:", "Probe failed", "8.8.8.8</p>"} {
		if strings.Contains(body, raw) {
			t.Errorf("raw error text %q reached the page", raw)
		}
	}
	if strings.Contains(body, "skip_probe") {
		t.Error("skip-probe offered for an address that the inventory refuses")
	}
}

// Why: a device that is off or not there yet is the case "Add without probing"
// exists for; the message must say so, under the Address field, without the
// dial error of the Go net package ("dial 127.0.0.1:8: connect: connection refused").
func TestManualAddUnreachableKeepsSkipProbeAndHidesTheDialError(t *testing.T) {
	e := setup(t)
	e.pr.err = fmt.Errorf("dial tcp 127.0.0.1:8: connect: connection refused: %w", tasmota.ErrUnreachable)
	_, body := e.do(t, "POST", "/devices/new", "admin", url.Values{"address": {"10.0.0.9"}})
	if !strings.Contains(body, `id="err-address"`) || !strings.Contains(body, "No device answered at this address") {
		t.Errorf("no sentence at the Address field: %s", body)
	}
	if strings.Contains(body, "connection refused") || strings.Contains(body, "dial tcp") {
		t.Error("the dial error reached the page")
	}
	if !strings.Contains(body, `name="skip_probe"`) {
		t.Error("an unreachable device can still be added without probing")
	}
	// A rejected web password is about the password, not about the address.
	e.pr.err = fmt.Errorf("probe: %w", tasmota.ErrAuth)
	_, body = e.do(t, "POST", "/devices/new", "admin", url.Values{"address": {"10.0.0.9"}})
	if tag := inputTag(t, body, "http_password"); !strings.Contains(tag, `aria-invalid="true"`) {
		t.Errorf("a refused web password does not mark the password input: %s", tag)
	}
	// An unknown failure says nothing technical and stays in the banner.
	e.pr.err = errors.New("something unforeseen: secret detail")
	_, body = e.do(t, "POST", "/devices/new", "admin", url.Values{"address": {"10.0.0.9"}})
	if strings.Contains(body, "secret detail") || !strings.Contains(body, "The server log has the details.") {
		t.Errorf("unknown probe error: %s", body)
	}
}

// Why: the button said "Add and probe" even when the box next to it said
// "without probing". One neutral label is always true.
func TestManualAddButtonIsNeutral(t *testing.T) {
	e := setup(t)
	_, body := e.do(t, "GET", "/devices/new", "admin", nil)
	if strings.Contains(body, "Add and probe") || !strings.Contains(body, ">Add device</button>") {
		t.Errorf("the submit button must read Add device: %s", body)
	}
}

// noNetworkEnv is an admin environment with no device network and a discovery fake.
func noNetworkEnv(t *testing.T, fd *fakeDiscovery) *env {
	t.Helper()
	fs := &fakeSetup{}
	e, svc, _, _ := sysEnvWithDeps(t, func(d *Deps) { d.Setup = fs; d.Discovery = fd })
	fs.svc = svc
	if _, err := svc.Apply(context.Background(), sysconfig.Request{Actor: "t", Clear: []string{"DEVICE_NETWORKS"}}); err != nil {
		t.Fatal(err)
	}
	return e
}

// Why: every submit fails with the outside-network error while no device
// network exists, and the scan tab already says so by disabling its button;
// the manual tab has to agree, with the reason beside the button.
func TestManualAddIsDisabledWithoutDeviceNetworkAndSaysWhy(t *testing.T) {
	e := noNetworkEnv(t, &fakeDiscovery{})
	_, body := e.do(t, "GET", "/devices/new", "admin", nil)
	btn := regexp.MustCompile(`<button type="submit" class="btn btn-primary"[^>]*>Add device</button>`).FindString(body)
	if !strings.Contains(btn, "disabled") || !strings.Contains(btn, `aria-describedby="add-off"`) || !strings.Contains(body, `id="add-off"`) {
		t.Errorf("Add device must be disabled with its reason: %q", btn)
	}
}

// Why: the same state on the scan tab. One reason, one setup link (the
// notice above every page): Scan now is off with its reason, and the tab does
// not repeat the notice in other words.
func TestDiscoveryWithoutDeviceNetworkDisablesScanAndDropsTheStartHint(t *testing.T) {
	e := noNetworkEnv(t, &fakeDiscovery{})
	_, body := e.do(t, "GET", "/discovery/scan", "admin", nil)
	btn := regexp.MustCompile(`<button type="submit" class="btn btn-primary"[^>]*>Scan now</button>`).FindString(body)
	if !strings.Contains(btn, "disabled") || !strings.Contains(btn, `aria-describedby="scan-off"`) || !strings.Contains(body, `id="scan-off"`) {
		t.Errorf("Scan now must be disabled with its reason: %q", btn)
	}
	if strings.Contains(body, "Add one in Settings") || strings.Count(body, "Open the setup") != 1 || strings.Contains(body, "settings/system?tab=network") {
		t.Error("the page must name the setup once, in the notice")
	}
}

// Why: a refused range is a problem with the Subnet input: the sentence sits
// under it (capitalised, no "scan range refused:" chain), the input is marked
// invalid and keeps what was typed, and no page banner repeats it.
func TestScanRangeErrorSitsAtTheRangesField(t *testing.T) {
	fd := &fakeDiscovery{startErr: fmt.Errorf("%w: 10.99.0.0/24 is outside the device networks", discovery.ErrScanRange)}
	e := setupWith(t, func(d *Deps) { d.Discovery = fd })
	r, body := e.do(t, "POST", "/discovery/scan", "admin", url.Values{"cidrs": {"10.99.0.0/24"}})
	if r.StatusCode != 422 {
		t.Fatalf("status %d", r.StatusCode)
	}
	if !strings.Contains(body, `id="err-cidrs"`) || !strings.Contains(body, "10.99.0.0/24 is outside the device networks.") {
		t.Errorf("no sentence under the Subnet field: %s", body)
	}
	if tag := inputTag(t, body, "cidrs"); !strings.Contains(tag, `aria-invalid="true"`) || !strings.Contains(tag, `value="10.99.0.0/24"`) {
		t.Errorf("Subnet is not marked invalid or lost the input: %s", tag)
	}
	if strings.Contains(body, "scan range refused") || strings.Contains(body, `role="alert"`) {
		t.Error("the raw chain or a duplicate banner is shown")
	}
	// Input that is no range at all is the same kind of problem.
	_, body = e.do(t, "POST", "/discovery/scan", "admin", url.Values{"cidrs": {"nonsense"}})
	if !strings.Contains(body, `id="err-cidrs"`) || !strings.Contains(body, "is not a range like 192.168.1.0/24") {
		t.Errorf("bad input: %s", body)
	}
}

// Why: "Show ignored" is a filter (decision 19): it sits above the table,
// shows how many are ignored, says whether it is on, and switches the list.
func TestShowIgnoredIsAFilterAboveTheTable(t *testing.T) {
	e, fd := setupDiscovery(t)
	fd.ignored = []discovery.Proposal{{ID: 9, Kind: discovery.KindNew, SeenAt: time.Now(), Device: model.Device{Name: "hidden-lamp", Address: "10.0.0.60", MAC: "aa:bb:cc:dd:ee:09"}}}
	_, body := e.do(t, "GET", "/devices/new", "admin", nil)
	sw := reShowIgnForm.FindString(body)
	if !strings.Contains(sw, `<input type="checkbox" name="ignored"`) || strings.Contains(sw, " checked") || !strings.Contains(sw, "Show ignored (1)") {
		t.Fatalf("Show ignored: %q", sw)
	}
	if strings.Index(body, sw) > strings.Index(body, "<table") || strings.Contains(body, "hidden-lamp") {
		t.Error("the switch must sit above the table, and ignored devices stay hidden")
	}
	_, body = e.do(t, "GET", "/devices/new?ignored=1", "admin", nil)
	if sw := reShowIgnForm.FindString(body); !strings.Contains(sw, `<input type="checkbox" name="ignored" checked`) || !strings.Contains(body, "hidden-lamp") {
		t.Error("the switch must stay on while ignored devices are listed")
	}
}

// Why: "so far" says the scan is still going; a finished scan found nothing.
func TestFinishedScanSaysNothingFoundWithoutSoFar(t *testing.T) {
	fd := &fakeDiscovery{scan: discovery.ScanStatus{ID: "abc123", State: discovery.ScanDone, Total: 4, Done: 4, StartedAt: time.Now()}}
	e := setupWith(t, func(d *Deps) { d.Discovery = fd })
	_, body := e.do(t, "GET", "/discovery/scan/abc123", "admin", nil)
	if strings.Contains(body, "so far") || !strings.Contains(body, "<h2>Nothing found</h2>") || !strings.Contains(body, "Scan finished.") {
		t.Errorf("finished scan: %s", body)
	}
	fd.scan.State = discovery.ScanRunning
	_, body = e.do(t, "GET", "/discovery/scan/abc123", "admin", nil)
	if !strings.Contains(body, "Nothing found so far") || !strings.Contains(body, ">Stop scan</button>") {
		t.Error("a running scan has not found anything yet, and can be stopped")
	}
	// #1129: nothing found is an answer only once the scan is over, so a running scan offers no way out yet
	for _, not := range []string{"Nothing answered", "Add by address", "Change range"} {
		if strings.Contains(body, not) {
			t.Errorf("a running scan shows %q", not)
		}
	}
}

// emptyScanEnv serves a finished scan of 192.168.1.0/24 that found nothing.
func emptyScanEnv(t *testing.T) *env {
	t.Helper()
	fd := &fakeDiscovery{scan: discovery.ScanStatus{ID: "abc123", State: discovery.ScanDone, Total: 254, Done: 254,
		CIDRs: []netip.Prefix{netip.MustParsePrefix("192.168.1.0/24")}, StartedAt: scanFixedTime.Add(-time.Minute), FinishedAt: scanFixedTime}}
	return setupWith(t, func(d *Deps) { d.Discovery = fd; d.Clock = noonClock{scanFixedTime.Add(time.Hour)} })
}

// Why (#1129): a scan that found nothing was a dead end: one fixed line, no next step, and a banner with
// four zeros. The person has two ways on (the range was wrong, or the device does not answer a scan), so
// the page offers both, names the range that was scanned, and says "no device found" once instead of
// counting zeros.
func TestEmptyFinishedScanOffersTheNextStepAndPrintsNoZeroCounter(t *testing.T) {
	e := emptyScanEnv(t)
	_, body := e.do(t, "GET", "/discovery/scan/abc123", "admin", nil)
	for _, want := range []string{
		"Nothing answered on 192.168.1.0/24. Check the range or add a device by address.",
		`href="/tf/devices/new#card-manual">Add by address</a>`,
		`href="#scan-cidrs">Change range</a>`,
		`id="scan-cidrs"`, // the target of Change range is the ranges field
		"254 addresses scanned, no Tasmota device found.",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("empty scan lacks %q: %s", want, body)
		}
	}
	for _, zero := range []string{"0 already known", "0 new", "0 ignored", "0 Tasmota"} {
		if strings.Contains(body, zero) {
			t.Errorf("the page prints the zero counter %q", zero)
		}
	}
	// the chips count All, New, Known and Ignored: on a scan without hits they would be four zeros that
	// filter nothing, right above "Nothing found"
	if strings.Contains(body, `class="chip`) {
		t.Errorf("the empty page lists filter chips: %s", body)
	}
}

// Why (#1129): the summary and the empty state say "scanned" and "nothing answered". After Stop scan that
// is false: only Done of the Total addresses were probed. The page says how far the scan got instead of
// claiming the whole range, and keeps the same two ways on.
func TestStoppedScanWithoutHitsSaysHowFarItGot(t *testing.T) {
	fd := &fakeDiscovery{scan: discovery.ScanStatus{ID: "abc123", State: discovery.ScanCancelled, Total: 1022, Done: 30,
		CIDRs: []netip.Prefix{netip.MustParsePrefix("10.0.0.0/22")}, StartedAt: scanFixedTime.Add(-time.Minute), FinishedAt: scanFixedTime}}
	e := setupWith(t, func(d *Deps) { d.Discovery = fd; d.Clock = noonClock{scanFixedTime.Add(time.Hour)} })
	_, body := e.do(t, "GET", "/discovery/scan/abc123", "admin", nil)
	for _, want := range []string{
		"30 of 1022 addresses scanned before the stop, no Tasmota device found.",
		"The scan was stopped after 30 of 1022 addresses. Nothing answered on those. Scan again or add a device by address.",
		`href="/tf/devices/new#card-manual">Add by address</a>`,
		`href="#scan-cidrs">Change range</a>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("stopped scan lacks %q: %s", want, body)
		}
	}
	for _, not := range []string{"1022 addresses scanned,", "Nothing answered on 10.0.0.0/22"} {
		if strings.Contains(body, not) {
			t.Errorf("a stopped scan claims %q", not)
		}
	}
}

// Why (#1129): a stopped scan that found devices still names how far it got, and keeps its found count.
func TestStoppedScanWithHitsKeepsTheFoundCount(t *testing.T) {
	e := scanEnv(t, 2, func(fd *fakeDiscovery) {
		fd.scan.State = discovery.ScanCancelled
		fd.scan.Done = 100
	})
	_, body := e.do(t, "GET", "/discovery/scan/abc123", "admin", nil)
	if !strings.Contains(body, "100 of 508 addresses scanned before the stop, 2 Tasmota devices: 2 already known.") {
		t.Errorf("stopped scan with hits: %s", body)
	}
}

// Why (#1129): leaving out the zero counters must not leave out what was found: the count of devices stays,
// each non-zero kind is named after it, and a single address reads in the singular.
func TestScanSummaryKeepsTheFoundCountAndOnlyDropsZeros(t *testing.T) {
	e := scanEnv(t, 2, nil)
	_, body := e.do(t, "GET", "/discovery/scan/abc123", "admin", nil)
	if !strings.Contains(body, "508 addresses scanned, 2 Tasmota devices: 2 already known.") {
		t.Errorf("two known devices: %s", body)
	}
	e = scanEnv(t, 2, scanMixed)
	_, body = e.do(t, "GET", "/discovery/scan/abc123", "admin", nil)
	if !strings.Contains(body, "508 addresses scanned, 7 Tasmota devices: 2 already known, 2 new, 1 ignored.") {
		t.Errorf("mixed scan: %s", body)
	}
	fd := &fakeDiscovery{scan: discovery.ScanStatus{ID: "abc123", State: discovery.ScanDone, Total: 1, Done: 1, StartedAt: time.Now()}}
	e = setupWith(t, func(d *Deps) { d.Discovery = fd })
	_, body = e.do(t, "GET", "/discovery/scan/abc123", "admin", nil)
	if !strings.Contains(body, "1 address scanned, no Tasmota device found.") {
		t.Errorf("one address: %s", body)
	}
}

// Why (#1129): "nothing answered" is true only when the scan found nothing. A filter without matches on
// a scan that found devices must not say so; it says the filter matches nothing and how to clear it.
func TestFilterWithoutMatchesDoesNotClaimNothingAnswered(t *testing.T) {
	e := scanEnv(t, 3, nil) // three known devices, none ignored
	_, body := e.do(t, "GET", "/discovery/scan/abc123?f=ignored", "admin", nil)
	if strings.Contains(body, "Nothing answered") || strings.Contains(body, "Add by address") {
		t.Errorf("devices answered, yet the page says nothing did: %s", body)
	}
	if !strings.Contains(body, "Clear filters") || !strings.Contains(body, `href="/tf/discovery/scan/abc123"`) {
		t.Errorf("a filter without matches offers the way back to All: %s", body)
	}
	// the same while the scan still runs: three hits are found, so "Nothing found so far" is false too
	e = scanEnv(t, 3, scanRunning)
	_, body = e.do(t, "GET", "/discovery/scan/abc123?f=new", "admin", nil)
	if strings.Contains(body, "Nothing found so far") || !strings.Contains(body, "Clear filters") {
		t.Errorf("a running scan with hits and a filter without matches: %s", body)
	}
}

// Why (#1129): the results page puts the ranges field, the status and the table in a card, like the scan
// box of the Add page, and the way back is a button. The card sits outside #scan, so the stream's final
// swap (it replaces #scan) leaves it in place.
func TestScanResultsPageSitsInACardWithAButtonBack(t *testing.T) {
	e := emptyScanEnv(t)
	_, body := e.do(t, "GET", "/discovery/scan/abc123", "admin", nil)
	card := strings.Index(body, `class="ucard"`)
	scan := strings.Index(body, `<div id="scan"`)
	if card < 0 || scan < card {
		t.Errorf("the scan body is not inside a card (card at %d, #scan at %d)", card, scan)
	}
	if !regexp.MustCompile(`<a class="btn[^"]*" href="/tf/devices/new">Back to Add devices</a>`).MatchString(body) {
		t.Errorf("Back to Add devices is not a button: %s", body)
	}
}

// Why: the Network scan tab shows the latest scan without a click (the tab is
// where the admin left it), and before any scan it says so instead of an empty table.
func TestScanTabShowsTheLatestScan(t *testing.T) {
	e, _ := setupDiscovery(t)
	_, body := e.do(t, "GET", "/discovery/scan", "admin", nil)
	if !strings.Contains(body, "Scan finished.") || !strings.Contains(body, "4 addresses scanned, 1 Tasmota device: 1 new.") {
		t.Errorf("latest scan: %s", body)
	}
	e2 := setupWith(t, func(d *Deps) { d.Discovery = &fakeDiscovery{} })
	_, body = e2.do(t, "GET", "/discovery/scan", "admin", nil)
	if !strings.Contains(body, "No scan yet") || strings.Contains(body, "<table") {
		t.Errorf("no scan yet: %s", body)
	}
}

// Why: a scan result is only useful with the next step on each row: a new
// device can be ignored or added (its proposal, prefilled), a known one opened,
// an ignored one restored. The filter chips count what is behind them.
func TestScanRowsOfferTheNextStep(t *testing.T) {
	now := time.Now()
	fd := &fakeDiscovery{
		props:   []discovery.Proposal{{ID: 4, Version: "v4", Kind: discovery.KindNew, Via: "scan", SeenAt: now, Device: model.Device{Name: "fresh", Address: "10.0.0.50", MAC: "aa:bb:cc:dd:ee:01"}}},
		ignored: []discovery.Proposal{{ID: 5, Kind: discovery.KindNew, Via: "scan", SeenAt: now, Device: model.Device{Name: "old", Address: "10.0.0.51", MAC: "aa:bb:cc:dd:ee:05"}}},
		scan: discovery.ScanStatus{ID: "abc123", State: discovery.ScanDone, Total: 254, Done: 254, StartedAt: now, FinishedAt: now,
			Hits: []discovery.Hit{
				{Address: "10.0.0.50", Port: 80, MAC: "aa:bb:cc:dd:ee:01", Name: "fresh", Version: "14.3.0", Outcome: "new proposal"},
				{Address: "10.0.0.51", Port: 80, MAC: "aa:bb:cc:dd:ee:05", Name: "old", Outcome: "new proposal"},
				{Address: "10.0.0.2", Port: 80, MAC: "aa:bb:cc:dd:ee:22", Name: "kitchen", Outcome: "known device"},
			}},
	}
	e := setupWith(t, func(d *Deps) { d.Discovery = fd })
	d2 := e.inv.devs[2]
	d2.MAC = "aa:bb:cc:dd:ee:22"
	e.inv.devs[2] = d2
	_, body := e.do(t, "GET", "/discovery/scan", "admin", nil)
	body = squash(body)
	for _, want := range []string{
		`href="/tf/devices/new?proposal=4#card-manual"`, `formaction="/tf/discovery/proposals/4/dismiss"`, `value="4:v4"`,
		`formaction="/tf/discovery/proposals/5/undismiss"`, ">Show again</button>",
		`href="/tf/devices/2"`, ">Already known</span>", ">attic<",
		`>All</span><span class="chip-n">3</span>`, `>New</span><span class="chip-n">1</span>`, `>Known</span><span class="chip-n">1</span>`, `>Ignored</span><span class="chip-n">1</span>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q", want)
		}
	}
	_, body = e.do(t, "GET", "/discovery/scan?f=known", "admin", nil)
	if strings.Contains(body, ">fresh<") || !strings.Contains(body, ">attic<") {
		t.Errorf("the Known chip must list only known devices: %s", body[strings.Index(body, "add-chips"):])
	}
}

// ---- import ----

// checkingInv is a recording inventory that refuses addresses outside 10.0.0.0/24,
// like inventory.Manager does with the device networks.
type checkingInv struct {
	recInv
	failUpsert error
}

func (c *checkingInv) CheckAddress(a string) error {
	if !strings.HasPrefix(a, "10.0.0.") {
		return fmt.Errorf("%w: %w: %s", inventory.ErrInvalid, inventory.ErrOutsideNetwork, a)
	}
	return nil
}

func (c *checkingInv) Upsert(ctx context.Context, actor string, d model.Device) (model.DeviceID, bool, error) {
	if c.failUpsert != nil {
		return 0, false, c.failUpsert
	}
	return c.recInv.Upsert(ctx, actor, d)
}

func checkingImportEnv(t *testing.T) (*env, *checkingInv) {
	t.Helper()
	inv := &checkingInv{}
	e := setupWith(t, func(d *Deps) { d.Import = importer.New(importer.Options{Inventory: inv}) })
	return e, inv
}

// Why: "0 skipped" next to a rejected line is wrong, and an address outside the
// device networks used to be listed as Create and then failed on apply. The
// plan must say Skip with the reason, so nobody finds out only after Apply.
func TestImportPlanSkipsRefusedRowsAndCountsRejectedLines(t *testing.T) {
	e, inv := checkingImportEnv(t)
	csv := `1,"lamp",10.0.0.9,,,bulb_1,1,1,0,0,1,80,"lamp",0,lamp,0` + "\n" +
		`2,"outside",8.8.8.8,,,bulb_1,1,1,0,0,1,80,"outside",0,out,0` + "\n" +
		`3,"bad row",,,,bulb_1,1,1,0,0,1,80,"bad",0,bad,0` + "\n"
	c, body := e.upload(t, "admin", part{"devices_csv", "devices.csv", "text/csv", csv})
	if c != 200 {
		t.Fatalf("status %d: %s", c, body)
	}
	for _, want := range []string{"</span> 1 new</span>", "</span> 0 matched</span>", "</span> 2 not imported</span>"} {
		if !strings.Contains(body, want) {
			t.Errorf("summary lacks %q: %s", want, body)
		}
	}
	if !strings.Contains(body, "address is outside the configured device networks") {
		t.Error("the outside row has no reason")
	}
	if len(inv.upserts) != 0 {
		t.Fatal("a plan must not write")
	}
}

// Why: a row that only carries a warning (port 99999 becomes 80, an encrypted
// password without its key) is still planned. Counting its error as a skipped
// row showed "1 to create, 1 skipped" for one row, and the same for every row
// of an encrypted export uploaded without the key file.
func TestImportPlanCountsOnlyRejectedLinesAsSkipped(t *testing.T) {
	e, _ := checkingImportEnv(t)
	csv := `1,"lamp",10.0.0.9,,,bulb_1,1,1,0,0,1,99999,"lamp",0,lamp,0` + "\n"
	_, body := e.upload(t, "admin", part{"devices_csv", "devices.csv", "text/csv", csv})
	if !strings.Contains(body, "</span> 1 new</span>") || !strings.Contains(body, "</span> 0 not imported</span>") {
		t.Errorf("a warning on a planned row is not a rejected row: %s", body)
	}
	if !strings.Contains(body, "Unusable port") {
		t.Errorf("the warning must still be shown: %s", body)
	}
}

// Why (#661): the plan counts lines and a problem that keeps its row is a note on that row. 1000
// rows with two non-fatal problems each (a port that cannot be used, an encrypted password
// without the key file) showed "Reject - 1950 more lines with errors" next to "0 reject": the
// page counted problems, and called warnings rejections.
func TestImportPlanCountsLinesAndNotesProblemsOnTheKeptRows(t *testing.T) {
	e, _ := importEnv(t)
	enc := "enc:v1:" + base64.StdEncoding.EncodeToString(make([]byte, 40))
	var csv strings.Builder
	for i := range 1000 {
		fmt.Fprintf(&csv, "%d,\"d%d\",10.%d.%d.1,admin,%s,bulb_1,1,1,0,0,1,99999,\"d%d\",0,t%d,0\n", i, i, i/250, i%250, enc, i, i)
	}
	c, body := e.upload(t, "admin", part{"devices_csv", "devices.csv", "text/csv", csv.String()})
	if c != 200 || !strings.Contains(body, "</span> 1000 new</span>") || !strings.Contains(body, "</span> 0 not imported</span>") {
		t.Fatalf("%d: counts: %.1500s", c, body)
	}
	if strings.Contains(body, "more lines with errors") || strings.Contains(body, "</span> Not imported</span>") {
		t.Error("a kept row is not a rejection: the plan has a Reject row for warnings")
	}
	if n := strings.Count(body, "Unusable port, using 80"); n != 1000 {
		t.Errorf("%d rows carry the port note, want 1000", n)
	}
	if n := strings.Count(body, "no key was given"); n != 1000 {
		t.Errorf("%d rows carry the key note, want 1000", n)
	}
}

// Why: a failed import line must not inherit the OTA hint "the update did not
// finish; the device keeps its old state".
func TestImportResultFailedBadgeHasNoUpdateHint(t *testing.T) {
	e, inv := checkingImportEnv(t)
	csv := `1,"lamp",10.0.0.9,,,bulb_1,1,1,0,0,1,80,"lamp",0,lamp,0` + "\n"
	_, plan := e.upload(t, "admin", part{"devices_csv", "devices.csv", "text/csv", csv})
	token := planToken(t, plan)
	inv.failUpsert = fmt.Errorf("boom")
	_, out := e.do(t, "POST", "/import/tasmoadmin/apply", "admin", url.Values{"plan": {token}})
	if !strings.Contains(out, `<span class="bdg t-danger"><span class="bdg-mark" aria-hidden="true">✕</span> Failed</span>`) || strings.Contains(out, "the update did not finish") {
		t.Errorf("failed badge: %s", out)
	}
}

// Why: a file with nothing usable gave an empty table header and an enabled
// "Apply import" that could only write nothing.
func TestImportPlanWithNothingToApplyHasNoApplyButton(t *testing.T) {
	e, _ := checkingImportEnv(t)
	csv := `1,"outside",8.8.8.8,,,bulb_1,1,1,0,0,1,80,"outside",0,out,0` + "\n"
	_, body := e.upload(t, "admin", part{"devices_csv", "devices.csv", "text/csv", csv})
	if strings.Contains(body, "Apply plan") || strings.Contains(body, `name="plan"`) {
		t.Errorf("nothing can be applied, yet the plan offers it: %s", body)
	}
	if !strings.Contains(body, "Nothing to import.") {
		t.Errorf("no explanation: %s", body)
	}
	// Only rejected lines: the line is listed as rejected, with its reason, and nothing can be applied.
	_, body = e.upload(t, "admin", part{"devices_csv", "devices.csv", "text/csv", `1,"bad",,,,bulb_1,1,1,0,0,1,80,"bad",0,bad,0` + "\n"})
	if strings.Contains(body, "Apply plan") || !strings.Contains(body, "Nothing to import.") || !strings.Contains(body, "devices.csv line 1") {
		t.Errorf("a file without rows: %s", body)
	}
}

// Why: the result must read like the plan: a badge per row (failed in the
// danger tone), host:port in Address (rows of one host differ by port only),
// and a short sentence instead of "inventory: invalid device: inventory: ...".
func TestImportResultUsesBadgesPortsAndSentences(t *testing.T) {
	e, inv := checkingImportEnv(t)
	csv := `1,"lamp",10.0.0.9,,,bulb_1,1,1,0,0,1,8080,"lamp",0,lamp,0` + "\n"
	_, plan := e.upload(t, "admin", part{"devices_csv", "devices.csv", "text/csv", csv})
	token := planToken(t, plan)
	inv.failUpsert = fmt.Errorf("inventory: invalid device: %w: %w: 10.0.0.9", inventory.ErrInvalid, inventory.ErrOutsideNetwork)
	_, out := e.do(t, "POST", "/import/tasmoadmin/apply", "admin", url.Values{"plan": {token}})
	if !strings.Contains(out, `<span class="bdg t-danger"><span class="bdg-mark" aria-hidden="true">✕</span> Failed</span>`) {
		t.Errorf("a failed row needs the danger badge: %s", out)
	}
	if !strings.Contains(out, "10.0.0.9") || !strings.Contains(out, ":8080") {
		t.Errorf("the port is dropped from the Address column: %s", out)
	}
	if !strings.Contains(out, "The address is outside the configured device networks.") || strings.Contains(out, "inventory:") {
		t.Errorf("detail is not a sentence: %s", out)
	}
}

// Why: the drop zone has one "Choose files" for all three TasmoAdmin files
// (the prototype's), so the server must tell them apart by name: a .csv is
// devices.csv, a .json MyConfig.json, anything else the key file; two files of
// one kind are refused instead of one silently winning.
func TestImportChooserSortsFilesByName(t *testing.T) {
	for name, want := range map[string]string{"devices.csv": "devices_csv", "DEVICES.CSV": "devices_csv", "MyConfig.json": "my_config", ".device-password.key": "key_file", "key": "key_file"} {
		if got := uploadField(name); got != want {
			t.Errorf("%s: %s, want %s", name, got, want)
		}
	}
	e, _ := checkingImportEnv(t)
	_, page := e.do(t, "GET", "/devices/new", "admin", nil)
	if !regexp.MustCompile(`<input type="file" name="files" multiple`).MatchString(page) || strings.Contains(page, `name="devices_csv"`) {
		t.Errorf("the drop zone needs one multi-file chooser: %s", page)
	}
	csv := `1,"lamp",10.0.0.9,,,bulb_1,1,1,0,0,1,80,"lamp",0,lamp,0` + "\n"
	c, body := e.upload(t, "admin", part{"files", "devices.csv", "text/csv", csv})
	if c != 200 || !strings.Contains(body, "</span> 1 new</span>") || !strings.Contains(body, "<b>devices.csv</b> uploaded from TasmoAdmin") {
		t.Errorf("a chosen devices.csv is not used: %d %s", c, body)
	}
	if c, _ := e.upload(t, "admin", part{"files", "a.csv", "text/csv", csv}, part{"files", "b.csv", "text/csv", csv}); c != 400 {
		t.Errorf("two devices.csv: %d, want 400", c)
	}
}

// Why: "Download report" hands over what the import did, for the admin's own
// records: only for the session that applied it, as CSV, with a name that a
// spreadsheet would run as a formula defused.
func TestImportReportDownload(t *testing.T) {
	e, _ := checkingImportEnv(t)
	if r, _ := e.do(t, "GET", "/import/tasmoadmin/report.csv", "admin", nil); r.StatusCode != 404 {
		t.Fatalf("no import yet: %d", r.StatusCode)
	}
	csv := `1,"=cmd|' /C calc'!A0",10.0.0.9,,,bulb_1,1,1,0,0,1,8080,"=cmd|' /C calc'!A0",0,lamp,0` + "\n"
	_, plan := e.upload(t, "admin", part{"devices_csv", "devices.csv", "text/csv", csv})
	_, out := e.do(t, "POST", "/import/tasmoadmin/apply", "admin", url.Values{"plan": {planToken(t, plan)}})
	if !strings.Contains(out, `href="/tf/import/tasmoadmin/report.csv"`) {
		t.Fatalf("the result offers no report: %s", out)
	}
	r, rep := e.do(t, "GET", "/import/tasmoadmin/report.csv", "admin", nil)
	if r.StatusCode != 200 || !strings.HasPrefix(r.Header.Get("Content-Type"), "text/csv") || !strings.Contains(r.Header.Get("Content-Disposition"), "attachment") {
		t.Fatalf("report: %d %v", r.StatusCode, r.Header)
	}
	if !strings.Contains(rep, "name,address,port,status,detail") || !strings.Contains(rep, "'=cmd") || !strings.Contains(rep, ",8080,created,") {
		t.Errorf("report body: %q", rep)
	}
	if r, _ := e.do(t, "GET", "/import/tasmoadmin/report.csv", "operator", nil); r.StatusCode != 403 {
		t.Errorf("operators must not download it: %d", r.StatusCode)
	}
}

// Why (N20): adding a device takes the fleet default device password only when
// the form asks for it (the prefill checkbox); a typed password always wins,
// and the default never appears in a page.
func TestAddDeviceDefaultPassword(t *testing.T) {
	e := setupWith(t, func(d *Deps) { d.DefaultDevicePassword = func() string { return "fleet-fake-pw" } })
	add := func(extra url.Values) model.Device {
		t.Helper()
		form := url.Values{"address": {"10.0.0.9"}, "name": {"x"}, "skip_probe": {"1"}}
		for k, v := range extra {
			form[k] = v
		}
		if r, _ := e.do(t, "POST", "/devices/new", "admin", form); r.StatusCode != 303 {
			t.Fatalf("%v: status %d", extra, r.StatusCode)
		}
		return e.inv.last
	}
	if d := add(nil); d.HTTPPassword != "" {
		t.Fatal("without the checkbox no password may be set")
	}
	if d := add(url.Values{"use_default_password": {"1"}}); d.HTTPPassword != "fleet-fake-pw" || d.HTTPUser != "" {
		t.Fatalf("default not used (user must stay Tasmota's admin): %q %q", d.HTTPUser, d.HTTPPassword)
	}
	if d := add(url.Values{"use_default_password": {"1"}, "http_password": {"typed-pw"}}); d.HTTPPassword != "typed-pw" {
		t.Fatal("a typed password must win over the default")
	}
	_, body := e.do(t, "GET", "/devices/new", "admin", nil)
	if strings.Contains(body, "fleet-fake-pw") {
		t.Fatal("the default password must never reach the browser")
	}
}

// ---- design v2 Add devices (P6) ----

// Why: "Test connection" is how an admin checks an address and password
// before committing: it probes and says what answered, and it must never add
// the device (nor send anything but the probe).
func TestManualTestConnectionProbesWithoutAdding(t *testing.T) {
	e := setup(t)
	e.pr.describe = model.Device{Name: "shed-light", MAC: "aa:bb:cc:00:00:01"}
	before := len(e.inv.devs)
	r, body := e.do(t, "POST", "/devices/new", "admin", url.Values{"address": {"10.0.0.88"}, "test": {"1"}})
	if r.StatusCode != 200 || !strings.Contains(body, "<b>Connected.</b> shed-light answered. Nothing was added yet.") {
		t.Fatalf("test result: %d %s", r.StatusCode, body)
	}
	if len(e.inv.devs) != before {
		t.Fatal("Test connection added the device")
	}
	if tag := inputTag(t, body, "address"); !strings.Contains(tag, `value="10.0.0.88"`) {
		t.Errorf("the form must keep the address for the real add: %s", tag)
	}
	e.pr.err = fmt.Errorf("probe: %w", tasmota.ErrUnreachable)
	_, body = e.do(t, "POST", "/devices/new", "admin", url.Values{"address": {"10.0.0.88"}, "test": {"1"}})
	if !strings.Contains(body, `id="err-address"`) || strings.Contains(body, "Connected.") || len(e.inv.devs) != before {
		t.Errorf("a failed test must say so at the address and add nothing: %s", body)
	}
}

// Why: a typed address with a space ("attic heater") is a typo, not a host that
// did not answer: the sentence says what to fix before anything is probed.
func TestManualAddressWithSpacesIsATypo(t *testing.T) {
	e := setup(t)
	e.pr.err = errors.New("must not be probed")
	r, body := e.do(t, "POST", "/devices/new", "admin", url.Values{"address": {"attic heater"}})
	if r.StatusCode != 422 || !strings.Contains(body, "Enter an IP address or host name without spaces, e.g. 192.168.1.80") || strings.Contains(body, "server log") {
		t.Fatalf("%d %s", r.StatusCode, body)
	}
}

// Why: the prototype's form has only the address and the password; name, port,
// tags, notes and the OTA exclusion are kept under "More options" (they are
// still saved), and the fold opens by itself when one of them needs fixing.
func TestManualMoreOptionsKeepTheOtherFields(t *testing.T) {
	e := setup(t)
	_, body := e.do(t, "GET", "/devices/new", "admin", nil)
	fold := regexp.MustCompile(`(?s)<details class="add-more"[^>]*>.*?</details>`).FindString(body)
	for _, name := range []string{"name", "port", "tags", "notes", "ota_excluded"} {
		if !strings.Contains(fold, `name="`+name+`"`) {
			t.Errorf("%s is not under More options", name)
		}
	}
	if strings.Contains(fold, "<details class=\"add-more\" open") {
		t.Error("the fold starts closed")
	}
	form := url.Values{"address": {"10.0.0.9"}, "name": {"porch"}, "port": {"8080"}, "tags": {"outside, lamp"}, "notes": {"n"}, "ota_excluded": {"1"}, "skip_probe": {"1"}}
	if r, _ := e.do(t, "POST", "/devices/new", "admin", form); r.StatusCode != 303 {
		t.Fatalf("status %d", r.StatusCode)
	}
	if d := e.inv.last; d.Name != "porch" || d.Port != 8080 || len(d.Tags) != 2 || d.Notes != "n" || !d.OTAExcluded {
		t.Errorf("More options were not saved: %+v", d)
	}
	_, body = e.do(t, "POST", "/devices/new", "admin", url.Values{"address": {"10.0.0.9"}, "port": {"99999"}})
	if !strings.Contains(body, `<details class="add-more" open`) || !strings.Contains(body, `id="err-port"`) {
		t.Errorf("a port error must open the fold: %s", body)
	}
}

// Why: "Add…" on a discovered device opens the manual form filled from it, with
// a banner that says so and a way back. The fleet default password is never
// sent to a discovered address (security review 2026-10-22): the prefilled form
// does not carry it, and the server ignores it for a prefilled form.
func TestAddFromDiscoveryPrefillsWithoutTheDefaultPassword(t *testing.T) {
	_, fd := setupDiscovery(t)
	fd.props[0].Device.Name = "Shed Light"
	fd.props[0].Device.Topic = "tasmota-5F3A21-6689"
	e := setupWith(t, func(d *Deps) {
		d.Discovery = fd
		d.DefaultDevicePassword = func() string { return "fleet-fake-pw" }
	})
	_, body := e.do(t, "GET", "/devices/new?proposal=1", "admin", nil)
	for _, want := range []string{"Prefilled from MQTT discovery:", "<b>Shed Light</b>", "tasmota-5F3A21-6689", `name="prefilled"`, `href="/tf/devices/new">Clear</a>`} {
		if !strings.Contains(body, want) {
			t.Errorf("prefill lacks %q", want)
		}
	}
	if tag := inputTag(t, body, "address"); !strings.Contains(tag, `value="10.0.0.50"`) {
		t.Errorf("address not prefilled: %s", tag)
	}
	manual := body[strings.Index(body, `<form class="add-manual"`):]
	manual = manual[:strings.Index(manual, "</form>")]
	if strings.Contains(manual, `name="use_default_password"`) || strings.Contains(body, "fleet-fake-pw") {
		t.Error("a prefilled form must not ask for the default password")
	}
	_, plain := e.do(t, "GET", "/devices/new", "admin", nil)
	plain = plain[strings.Index(plain, `<form class="add-manual"`):]
	if !strings.Contains(plain, `name="use_default_password" value="1"`) || !strings.Contains(plain, "Uses the default device password") {
		t.Error("a typed address keeps the default password (N20)")
	}
	if strings.Contains(plain, "••") || strings.Contains(plain, "Prefilled from Settings") {
		t.Error("the default password is not on the page, so the field must not show dots or claim to be prefilled (#1130)")
	}
	form := url.Values{"address": {"10.0.0.50"}, "prefilled": {"MQTT discovery"}, "use_default_password": {"1"}, "skip_probe": {"1"}}
	if r, _ := e.do(t, "POST", "/devices/new", "admin", form); r.StatusCode != 303 || e.inv.last.HTTPPassword != "" {
		t.Fatalf("the default went to a discovered address: %d %q", r.StatusCode, e.inv.last.HTTPPassword)
	}
	// A proposal that is not a new device (an address change) prefills nothing.
	_, body = e.do(t, "GET", "/devices/new?proposal=2", "admin", nil)
	if strings.Contains(body, "Prefilled from MQTT") || strings.Contains(body, "Prefilled from network") {
		t.Error("an address change must not prefill the add form")
	}
}

// Why: "Add N selected" and "Ignore selected" act on the ticked rows only, each
// accept still tied to the version the admin saw; a failure is reported with
// the device's name and the others are still added.
func TestDiscoveredSelectionAddsAndIgnores(t *testing.T) {
	e, fd := setupDiscovery(t)
	fd.props = append(fd.props, discovery.Proposal{ID: 7, Version: "v7", Kind: discovery.KindNew, Via: "scan", SeenAt: time.Now(), Device: model.Device{Name: "porch", Address: "10.0.0.57", MAC: "aa:bb:cc:dd:ee:07"}})
	r, _ := e.do(t, "POST", "/discovery/proposals/accept", "admin", url.Values{"id": {"1:v1", "7:v7"}})
	if r.StatusCode != 303 || len(fd.accepted) != 2 || fd.versions[0] != "v1" || fd.versions[1] != "v7" {
		t.Fatalf("add selected: %d accepted %v versions %v", r.StatusCode, fd.accepted, fd.versions)
	}
	// An address change cannot be added as a new device through the selection.
	r, body := e.do(t, "POST", "/discovery/proposals/accept", "admin", url.Values{"id": {"2:v2"}})
	if r.StatusCode != 409 || len(fd.accepted) != 2 || !strings.Contains(body, "0 devices added, 1 not") {
		t.Fatalf("address change via selection: %d %v", r.StatusCode, fd.accepted)
	}
	if r, _ := e.do(t, "POST", "/discovery/proposals/accept", "admin", url.Values{}); r.StatusCode != 422 {
		t.Errorf("nothing selected: %d", r.StatusCode)
	}
	r, _ = e.do(t, "POST", "/discovery/proposals/dismiss", "admin", url.Values{"id": {"1:v1", "7:v7"}})
	if r.StatusCode != 303 || len(fd.dismissed) != 2 {
		t.Fatalf("ignore selected: %d %v", r.StatusCode, fd.dismissed)
	}
	for _, path := range []string{"/discovery/proposals/accept", "/discovery/proposals/dismiss"} {
		if r, _ := e.do(t, "POST", path, "operator", url.Values{"id": {"1:v1"}}); r.StatusCode != 403 {
			t.Errorf("%s as operator: %d", path, r.StatusCode)
		}
	}
}

// postedTwice builds the form the browser sends: the New devices list draws every row
// twice (table row and phone card), both with a ticked box in the same form, and
// select.js ticks both, so every ticked id is posted twice by design (#836).
func postedTwice(t *testing.T, ids ...string) url.Values {
	t.Helper()
	return url.Values{"id": append(slices.Clone(ids), ids...)}
}

func discoveryProposal(id int64, name string) discovery.Proposal {
	return discovery.Proposal{ID: id, Version: fmt.Sprintf("v%d", id), Kind: discovery.KindNew, Via: "scan", SeenAt: time.Now(), Device: model.Device{Name: name, Address: fmt.Sprintf("10.0.0.%d", 50+id), MAC: fmt.Sprintf("aa:bb:cc:dd:ee:%02d", id)}}
}

// Why: a device must be added once and reported once. The second copy of a posted id
// found the proposal already taken, so the page answered 409 "N added, N not: #1 is no
// longer listed" for devices that were in fact all added (#836). The fake takes an
// accepted proposal off the list like the service does.
func TestDiscoveredAddSelectedCountsAPostedIDOnce(t *testing.T) {
	e, fd := setupDiscovery(t)
	fd.consume = true
	fd.props = append(fd.props, discoveryProposal(7, "porch"), discoveryProposal(8, "shed"))
	r, body := e.do(t, "POST", "/discovery/proposals/accept", "admin", postedTwice(t, "1:v1", "7:v7"))
	if r.StatusCode != 303 || !slices.Equal(fd.accepted, []int64{1, 7}) {
		t.Fatalf("add selected with every id twice: %d accepted %v (want 303, [1 7]): %s", r.StatusCode, fd.accepted, body)
	}
	// The result says how many were added: after a bulk add of N devices a singular
	// "Device added." would be misleading (#836).
	loc := r.Header.Get("Location")
	if !strings.Contains(loc, "ok=accepted") || !strings.Contains(loc, "n=2") {
		t.Fatalf("redirect %q does not carry the added count (want ok=accepted and n=2)", loc)
	}
	_, page := e.do(t, "GET", strings.TrimPrefix(loc, "/tf"), "admin", nil)
	if !strings.Contains(page, "2 devices added.") {
		t.Errorf("result page after adding two devices lacks %q: %s", "2 devices added.", page)
	}
	// A real failure is still named, once, next to the devices that were added.
	r, body = e.do(t, "POST", "/discovery/proposals/accept", "admin", postedTwice(t, "8:v8", "9:v9"))
	if r.StatusCode != 409 || !strings.Contains(body, "1 device added, 1 not: #9 is no longer listed.") {
		t.Fatalf("one real failure among repeated ids: %d %s", r.StatusCode, body)
	}
}

// Why: a dismissed proposal stays on the list (hidden), so a repeated Dismiss succeeds
// again and writes a second audit entry; the second copy of a posted id must not run
// (#836). Only the dedupe keeps the log and the "N ignored" count honest.
func TestDiscoveredIgnoreSelectedDismissesAPostedIDOnce(t *testing.T) {
	e, fd := setupDiscovery(t)
	fd.props = append(fd.props, discoveryProposal(7, "porch"))
	r, _ := e.do(t, "POST", "/discovery/proposals/dismiss", "admin", postedTwice(t, "1:v1", "7:v7"))
	if r.StatusCode != 303 || !slices.Equal(fd.dismissed, []int64{1, 7}) {
		t.Fatalf("ignore selected with every id twice: %d dismissed %v (want 303, [1 7])", r.StatusCode, fd.dismissed)
	}
}

// Why: "Add N selected" must only add what the admin saw. An id without its
// version ("7" or "7:") made AcceptVersion skip the stale-proposal check, so a
// forged or outdated form could add a device whose proposal had changed since
// (for example a spoofed MQTT announcement that took over the address). Like a
// single accept, the selection is refused as out of date and nothing is added.
func TestDiscoveredSelectionRefusesAnIDWithoutVersion(t *testing.T) {
	e, fd := setupDiscovery(t)
	for _, ids := range [][]string{{"1"}, {"1:"}, {"1:v1", "7"}} {
		r, body := e.do(t, "POST", "/discovery/proposals/accept", "admin", url.Values{"id": ids})
		if r.StatusCode != 422 || !strings.Contains(body, "The form is out of date.") {
			t.Errorf("ids %v: %d, want 422 out of date", ids, r.StatusCode)
		}
	}
	if len(fd.accepted) != 0 {
		t.Fatalf("accepted without a version: %v (versions %q)", fd.accepted, fd.versions)
	}
}

// Why: with MQTT discovery off only scans find devices; the tab must say so
// (and link the setting) instead of waiting for announcements that never come.
func TestDiscoveredSaysWhenMQTTDiscoveryIsOff(t *testing.T) {
	_, fd := setupDiscovery(t)
	e := setupWith(t, func(d *Deps) {
		d.Discovery = fd
		d.MQTT = func() string { return "disabled" }
	})
	_, body := e.do(t, "GET", "/devices/new", "admin", nil)
	if !strings.Contains(body, "<b>MQTT discovery is switched off.</b> Only network scans find new devices.") {
		t.Errorf("no discovery-off notice: %s", body)
	}
	e2 := setupWith(t, func(d *Deps) {
		d.Discovery = fd
		d.MQTT = func() string { return "connected" }
	})
	_, body = e2.do(t, "GET", "/devices/new", "admin", nil)
	if strings.Contains(body, "MQTT discovery is switched off") {
		t.Error("the notice shows while discovery listens")
	}
}

// Why: a device with SetOption128 0 that is reached by an address that is not
// its hostname or IP answers nothing to /cm. "No device answered" would send
// the person to the network; the page must name the setting (issue #63).
func TestManualAddRefusedHTTPAPINamesSetOption128(t *testing.T) {
	e := setup(t)
	e.pr.err = fmt.Errorf("probe: %w", tasmota.ErrHTTPAPIRefused)
	_, body := e.do(t, "POST", "/devices/new", "admin", url.Values{"address": {"10.0.0.9"}})
	if !strings.Contains(body, `id="err-address"`) || !strings.Contains(body, "SetOption128 1") {
		t.Errorf("no SetOption128 hint under the Address field: %s", body)
	}
	if strings.Contains(body, "No device answered") {
		t.Error("the generic unreachable sentence hides the cause")
	}
}

// ---- the Add page (#410) ----

// Why: #410 replaced the four tabs by one page, so there are fewer clicks: all four ways to add
// devices must be on /devices/new, Discovered and Network scan in the wide column and Add manually
// and Import in the narrow one, and on a phone the reading order is Discovered, Add manually,
// Network scan, Import (rank classes). A box of a service that is off is left out.
func TestAddPageHoldsFourBoxesInTwoStacks(t *testing.T) {
	_, fd := setupDiscovery(t)
	e := setupWith(t, func(d *Deps) {
		d.Discovery = fd
		d.Import = importer.New(importer.Options{Inventory: &checkingInv{}})
	})
	_, body := e.do(t, "GET", "/devices/new", "admin", nil)
	wide := strings.Index(body, `<div class="cstack cstack-w2">`)
	narrow := strings.Index(body[wide+1:], `<div class="cstack">`) + wide + 1
	if wide < 0 || narrow <= wide {
		t.Fatalf("no wide stack before a narrow one: %d %d", wide, narrow)
	}
	at := func(id string) int { return strings.Index(body, `id="card-`+id+`"`) }
	for _, c := range []struct {
		id   string
		rank string
		in   [2]int
	}{{"discovered", "r1", [2]int{wide, narrow}}, {"scan", "r3", [2]int{wide, narrow}}, {"manual", "r2", [2]int{narrow, len(body)}}, {"import", "r4", [2]int{narrow, len(body)}}} {
		i := at(c.id)
		if i < c.in[0] || i > c.in[1] {
			t.Errorf("box %s is not in its stack (%d not in %v)", c.id, i, c.in)
		}
		if !strings.Contains(body[i-60:i], c.rank) {
			t.Errorf("box %s lacks its phone rank %s: %s", c.id, c.rank, body[i-60:i])
		}
	}
	if strings.Contains(body, `aria-label="Add devices"`) || strings.Contains(body, `class="utabs"`) {
		t.Error("the Add page still has tabs")
	}
	// without discovery and import only the manual form is left
	_, plain := setup(t).do(t, "GET", "/devices/new", "admin", nil)
	for _, gone := range []string{`id="card-discovered"`, `id="card-scan"`, `id="card-import"`} {
		if strings.Contains(plain, gone) {
			t.Errorf("a box of a service that is off: %s", gone)
		}
	}
	if !strings.Contains(plain, `id="card-manual"`) {
		t.Error("no manual box")
	}
}

// Why: the tab routes are gone for good (no redirects before 1.0, maintainer's rule); a request to
// one answers the app's own not-found page, so a stale bookmark is visibly stale.
func TestOldAddTabRoutesAreGone(t *testing.T) {
	_, fd := setupDiscovery(t)
	e := setupWith(t, func(d *Deps) {
		d.Discovery = fd
		d.Import = importer.New(importer.Options{Inventory: &checkingInv{}})
	})
	for _, p := range []string{"/discovery", "/import/tasmoadmin"} {
		if r, _ := e.do(t, "GET", p, "admin", nil); r.StatusCode != 404 {
			t.Errorf("GET %s: %d, want 404", p, r.StatusCode)
		}
	}
}

// Why: the Network scan box is the short way: a range, Scan now and one line about the last scan
// that says WHEN it ran (a day stamp: the last scan can be days old, a bare clock time would lie)
// with a link to all results, where the table and the live stream are.
func TestScanBoxSummarisesTheLastScanAndLinksItsResults(t *testing.T) {
	now := time.Now()
	fd := &fakeDiscovery{
		scan: discovery.ScanStatus{ID: "abc123", State: discovery.ScanDone, Total: 254, Done: 254,
			StartedAt: now.Add(-72 * time.Hour), FinishedAt: now.Add(-72*time.Hour + 6*time.Second),
			Hits: []discovery.Hit{{Address: "10.0.0.50", Port: 80, MAC: "aa:bb:cc:dd:ee:01", Name: "n", Outcome: "new proposal"}}},
		props: []discovery.Proposal{{ID: 4, Version: "v4", Kind: discovery.KindNew, Via: "scan", SeenAt: now, Device: model.Device{Name: "n", Address: "10.0.0.50", MAC: "aa:bb:cc:dd:ee:01"}}},
	}
	e := setupWith(t, func(d *Deps) { d.Discovery = fd })
	_, body := e.do(t, "GET", "/devices/new", "admin", nil)
	box := body[strings.Index(body, `id="card-scan"`):]
	box = box[:strings.Index(box, "</section>")]
	for _, want := range []string{`name="cidrs"`, ">Scan now</button>", `data-ts="relative"`, "took 6s",
		"254 addresses scanned, 1 Tasmota device: 1 new (in Discovered).", `href="/tf/discovery/scan/abc123">All results</a>`} {
		if !strings.Contains(box, want) {
			t.Errorf("scan box lacks %q: %s", want, box)
		}
	}
	if regexp.MustCompile(`Last scan [^<]*\d\d:\d\d:\d\d`).MatchString(box) {
		t.Error("the moment of the last scan is a bare clock time")
	}
	if strings.Contains(box, "<table") {
		t.Error("the results table belongs on the results page")
	}
}

// Why (#1113): the box's line about the scheduled scan leads to where that schedule is set. The scan settings moved to
// the Network & discovery tab and the old tab address opens General, so the link must name and open that tab's card.
func TestScanBoxLinksTheScanSettings(t *testing.T) {
	e, _, _, _ := sysEnvWithDeps(t, func(d *Deps) { d.Discovery = &fakeDiscovery{} })
	_, body := e.do(t, "GET", "/devices/new", "admin", nil)
	if !strings.Contains(body, `<a href="/tf/settings/system?tab=network#card-scan">Settings → Network & discovery</a>`) {
		t.Error("the scheduled scan line must link the scan card on the Network & discovery tab")
	}
}

// Why: a scan that runs is watched on the results page (live stream); the box must not offer a second
// start and says where to watch.
func TestScanBoxOfARunningScanLinksTheLiveView(t *testing.T) {
	fd := &fakeDiscovery{scan: discovery.ScanStatus{ID: "abc123", State: discovery.ScanRunning, Total: 254, Done: 40, StartedAt: time.Now()}}
	e := setupWith(t, func(d *Deps) { d.Discovery = fd })
	_, body := e.do(t, "GET", "/devices/new", "admin", nil)
	box := body[strings.Index(body, `id="card-scan"`):]
	box = box[:strings.Index(box, "</section>")]
	if !strings.Contains(box, "40 of 254 addresses") || !strings.Contains(box, `href="/tf/discovery/scan/abc123">Watch the scan</a>`) {
		t.Errorf("no way to watch the running scan: %s", box)
	}
	if !regexp.MustCompile(`<button type="submit" class="btn btn-primary" disabled[^>]*>Scan now</button>`).MatchString(box) {
		t.Error("Scan now is offered while a scan runs")
	}
}

// Why: the trail of the Add page and of the results page: Devices / List / Add devices, and Devices / List / Add
// devices / Network scan, so the way back to Add devices is one click; Add devices is the List's button and no menu
// entry (#1106), so it lights List. The list page draws no trail (two steps only repeat the menu, #1106) and keeps
// its heading "Devices".
func TestTrailsOfListAddAndScanResults(t *testing.T) {
	_, fd := setupDiscovery(t)
	e := setupWith(t, func(d *Deps) { d.Discovery = fd })
	crumbs := func(path string) string {
		_, body := e.do(t, "GET", path, "admin", nil)
		i := strings.Index(body, `<nav class="crumbs"`)
		if i < 0 {
			return ""
		}
		return regexp.MustCompile(`<[^>]*>`).ReplaceAllString(body[i:i+strings.Index(body[i:], "</nav>")], "")
	}
	for path, want := range map[string]string{
		"/devices":               "",
		"/devices/new":           "Devices/List/Add devices",
		"/discovery/scan":        "Devices/List/Add devices/Network scan",
		"/discovery/scan/abc123": "Devices/List/Add devices/Network scan",
	} {
		if got := strings.Join(strings.Fields(crumbs(path)), ""); got != strings.ReplaceAll(want, " ", "") {
			t.Errorf("%s: trail %q, want %q", path, got, want)
		}
	}
	_, body := e.do(t, "GET", "/devices", "admin", nil)
	if !strings.Contains(body, "<h1>Devices</h1>") {
		t.Error("the list page lost its heading")
	}
}

// ---- one first route, Ignore and Add only (#1110) ----

// rowActions are the labels of the buttons and button links in one piece of markup, in order.
var reRowAction = regexp.MustCompile(`<(?:a|button)\b[^>]*class="btn[^"]*"[^>]*>([^<]*)</(?:a|button)>`)

func rowActions(markup string) []string {
	var out []string
	for _, m := range reRowAction.FindAllStringSubmatch(markup, -1) {
		out = append(out, strings.TrimSpace(m[1]))
	}
	return out
}

// Why (A3-002): a discovered row offered Ignore, "Add…" and "Add", and the only difference between the two Adds was
// a tooltip ("Add with a web password") that a phone never shows. A device that needs its password is now found by
// the plain Add itself (it opens the form), so a row, in the table and on the phone card, has two actions that differ.
func TestDiscoveredRowHasTwoActionsIgnoreAndAdd(t *testing.T) {
	e, _ := setupDiscovery(t)
	_, body := e.do(t, "GET", "/devices/new", "admin", nil)
	row := rowWith(discTable(body), `value="1:v1"`)
	if row == "" {
		t.Fatal("no table row for the new device")
	}
	cards := between(body, `<div class="add-cards">`, `<div class="add-why"`)
	card := cards[strings.Index(cards, `value="1:v1"`):]
	card = card[:strings.Index(card, `</div></div>`)]
	for name, markup := range map[string]string{"table row": row, "phone card": card} {
		if got := rowActions(markup); !slices.Equal(got, []string{"Ignore", "Add"}) {
			t.Errorf("%s actions = %q, want exactly Ignore and Add", name, got)
		}
		if strings.Contains(markup, "Add…") || strings.Contains(markup, "Add with a web password") {
			t.Errorf("%s still offers the second Add: %s", name, markup)
		}
	}
}

// Why (A3-016): after Add the person stayed on the list with a toast and had to find the device; the manual add
// already opened the device. Both routes end on the device page now. The dashboard's Add posts no "from" and keeps
// the person on the dashboard, where the row then leaves Needs attention.
func TestAddOpensTheAddedDeviceAndTheDashboardStaysPut(t *testing.T) {
	e, fd := setupDiscovery(t)
	_, page := e.do(t, "GET", "/devices/new", "admin", nil)
	if form := reNewdevForm.FindString(page); !strings.Contains(form, `<input type="hidden" name="from" value="add">`) {
		t.Fatalf("the Discovered form does not say it is the Add page: %s", form)
	}
	r, _ := e.do(t, "POST", "/discovery/proposals/1/accept", "admin", url.Values{"version": {"v1"}, "from": {"add"}})
	if loc := r.Header.Get("Location"); r.StatusCode != 303 || loc != "/tf/devices/5?ok=added" {
		t.Fatalf("Add from the Add page: %d %q, want 303 to the new device", r.StatusCode, loc)
	}
	r, _ = e.do(t, "POST", "/discovery/proposals/1/accept", "admin", url.Values{"version": {"v1"}})
	if loc := r.Header.Get("Location"); r.StatusCode != 303 || loc != "/tf/" {
		t.Fatalf("Add from the dashboard: %d %q, want 303 back to the dashboard", r.StatusCode, loc)
	}
	// Apply of an address change is not an add: it returns to the list with its notice, from either page.
	for _, form := range []url.Values{{"version": {"v2"}, "from": {"add"}}, {"version": {"v2"}}} {
		r, _ = e.do(t, "POST", "/discovery/proposals/2/accept", "admin", form)
		if loc := r.Header.Get("Location"); r.StatusCode != 303 || loc != "/tf/devices/new?ok=moved" {
			t.Errorf("Apply (%v): %d %q, want the list with ok=moved", form, r.StatusCode, loc)
		}
	}
	if len(fd.accepted) != 4 {
		t.Errorf("accepted %v", fd.accepted)
	}
}

// Why (#1110, decision 9): a device that answers the MAC check with 401 is behind a web password. Add (from the Add
// page and from the dashboard) opens the address form filled from it, with the sentence at the password field, instead
// of adding a device TasmoFleet cannot log in to. The form stays a prefilled one: the fleet default password is not
// offered and not sent to the discovered address (safety rule 4, security review 2026-10-22).
func TestAddOfADeviceThatNeedsItsPasswordOpensTheFilledForm(t *testing.T) {
	_, fd := setupDiscovery(t)
	fd.acceptErr = map[int64]error{1: fmt.Errorf("%w: 10.0.0.50", discovery.ErrNeedsPassword)}
	e := setupWith(t, func(d *Deps) {
		d.Discovery = fd
		d.DefaultDevicePassword = func() string { return "fleet-fake-pw" }
	})
	const form = "/tf/devices/new?proposal=1&need=password"
	for _, post := range []url.Values{{"version": {"v1"}, "from": {"add"}, "use_default_password": {"1"}}, {"version": {"v1"}}} {
		r, _ := e.do(t, "POST", "/discovery/proposals/1/accept", "admin", post)
		if loc := r.Header.Get("Location"); r.StatusCode != 303 || loc != form {
			t.Fatalf("Add (%v) of a device that needs its password: %d %q, want 303 to %s", post, r.StatusCode, loc, form)
		}
	}
	if len(fd.accepted) != 0 {
		t.Fatalf("a device was added: %v", fd.accepted)
	}
	_, body := e.do(t, "GET", strings.TrimPrefix(form, "/tf"), "admin", nil)
	wantFieldError(t, body, "http_password", "This device needs its web password.")
	if tag := inputTag(t, body, "address"); !strings.Contains(tag, `value="10.0.0.50"`) {
		t.Errorf("the address is not filled in: %s", tag)
	}
	manual := between(body, `<form class="add-manual"`, "</form>")
	if !strings.Contains(manual, `name="prefilled"`) || strings.Contains(manual, `name="use_default_password"`) || strings.Contains(body, "fleet-fake-pw") {
		t.Errorf("the form must be a prefilled one without the default password: %s", manual)
	}
	post := url.Values{"address": {"10.0.0.50"}, "prefilled": {"MQTT discovery"}, "use_default_password": {"1"}, "skip_probe": {"1"}}
	if r, _ := e.do(t, "POST", "/devices/new", "admin", post); r.StatusCode != 303 || e.inv.last.HTTPPassword != "" {
		t.Fatalf("the default went to the discovered address: %d %q", r.StatusCode, e.inv.last.HTTPPassword)
	}
	// The sentence belongs to a listed new device only: a gone proposal or an address change opens the plain form.
	for _, q := range []string{"proposal=99&need=password", "proposal=2&need=password", "need=password"} {
		if _, plain := e.do(t, "GET", "/devices/new?"+q, "admin", nil); strings.Contains(plain, "needs its web password") {
			t.Errorf("?%s shows the sentence without a listed new device", q)
		}
	}
}

// Why (#1110): "Add N selected" must not stop at a device that needs its password, and must not hide it in a
// danger sentence either. It adds the others; the banner says how many were added, names each device that needs
// its web password with a link to its filled-in form, and leads to the device list.
func TestAddSelectedNamesTheDevicesThatNeedTheirPassword(t *testing.T) {
	e, fd := setupDiscovery(t)
	fd.props = append(fd.props, discoveryProposal(7, "porch"), discoveryProposal(8, "shed"))
	fd.acceptErr = map[int64]error{7: fmt.Errorf("%w: 10.0.0.57", discovery.ErrNeedsPassword)}
	r, body := e.do(t, "POST", "/discovery/proposals/accept", "admin", postedTwice(t, "1:v1", "7:v7", "8:v8"))
	if r.StatusCode != 200 || !slices.Equal(fd.accepted, []int64{1, 8}) {
		t.Fatalf("add selected with one device behind a password: %d accepted %v, want 200 and [1 8]", r.StatusCode, fd.accepted)
	}
	banner := between(body, `<div class="banner t-warn`, `</div></div>`)
	for _, want := range []string{"2 devices added.", "1 needs its web password:",
		`<a href="/tf/devices/new?proposal=7&amp;need=password">porch</a>.`, `href="/tf/devices"`, "Open the device list"} {
		if !strings.Contains(banner, want) {
			t.Errorf("the banner lacks %q: %s", want, banner)
		}
	}
	if strings.Contains(body, `class="banner t-danger`) {
		t.Error("a device that needs its password is reported as a failure")
	}
	// Mixed with a real failure, each keeps its own words: the failure in the danger banner, the password in its own.
	fd.accepted = nil
	r, body = e.do(t, "POST", "/discovery/proposals/accept", "admin", url.Values{"id": {"7:v7", "8:v8", "9:v9"}})
	if r.StatusCode != 409 || !strings.Contains(body, "1 device added, 1 not: #9 is no longer listed.") {
		t.Fatalf("a stale row among them: %d %s", r.StatusCode, between(body, `<main`, `</main>`))
	}
	if !strings.Contains(between(body, `<div class="banner t-warn`, `</div></div>`), `proposal=7&amp;need=password`) {
		t.Error("the device that needs its password is not named beside the failure")
	}
}

// Why (#1110): when every ticked row needs its web password, nothing was added. A banner that says "0 devices added"
// and offers the device list leads nowhere; the person's next step is the password of each device. One such row is
// the single Add of that row: its filled-in form opens. Several are named, each linked to its form, without a count of
// the added and without the list.
func TestAddSelectedOfOnlyDevicesThatNeedTheirPasswordLeadsToTheirForms(t *testing.T) {
	e, fd := setupDiscovery(t)
	fd.props = append(fd.props, discoveryProposal(7, "porch"), discoveryProposal(8, "shed"))
	fd.acceptErr = map[int64]error{
		7: fmt.Errorf("%w: 10.0.0.57", discovery.ErrNeedsPassword),
		8: fmt.Errorf("%w: 10.0.0.58", discovery.ErrNeedsPassword),
	}
	r, _ := e.do(t, "POST", "/discovery/proposals/accept", "admin", url.Values{"id": {"7:v7"}})
	if loc := r.Header.Get("Location"); r.StatusCode != 303 || loc != "/tf/devices/new?proposal=7&need=password" {
		t.Errorf("one row that needs its password: %d %q, want its filled-in form as a single Add", r.StatusCode, loc)
	}
	r, body := e.do(t, "POST", "/discovery/proposals/accept", "admin", url.Values{"id": {"7:v7", "8:v8"}})
	if r.StatusCode != 200 || len(fd.accepted) != 0 {
		t.Fatalf("two rows that need their password: %d accepted %v, want 200 and none", r.StatusCode, fd.accepted)
	}
	banner := between(body, `<div class="banner t-warn`, `</div></div>`)
	if want := `2 devices need their web password: <a href="/tf/devices/new?proposal=7&amp;need=password">porch</a>, <a href="/tf/devices/new?proposal=8&amp;need=password">shed</a>.`; !strings.Contains(banner, want) {
		t.Errorf("the banner does not name both devices with their forms: %s", banner)
	}
	for _, not := range []string{"0 devices added", "Open the device list"} {
		if strings.Contains(banner, not) {
			t.Errorf("nothing was added, yet the banner says %q: %s", not, banner)
		}
	}
}

// Why (A3-016): after "Add N selected" the person stays on the list (they may add more) with a banner that says how
// many were added and leads to the list where they now are. One device added is the single Add: it opens the device.
func TestAddSelectedSaysHowManyAndOneOpensTheDevice(t *testing.T) {
	e, fd := setupDiscovery(t)
	fd.props = append(fd.props, discoveryProposal(7, "porch"))
	r, _ := e.do(t, "POST", "/discovery/proposals/accept", "admin", url.Values{"id": {"1:v1", "7:v7"}})
	loc := r.Header.Get("Location")
	if r.StatusCode != 303 || !strings.Contains(loc, "ok=accepted") || !strings.Contains(loc, "n=2") {
		t.Fatalf("two added: %d %q", r.StatusCode, loc)
	}
	_, page := e.do(t, "GET", strings.TrimPrefix(loc, "/tf"), "admin", nil)
	banner := between(page, `<div class="banner t-ok`, `</div></div>`)
	if !strings.Contains(banner, "2 devices added.") || !strings.Contains(banner, `href="/tf/devices"`) {
		t.Errorf("no banner with the count and the list: %s", banner)
	}
	r, _ = e.do(t, "POST", "/discovery/proposals/accept", "admin", url.Values{"id": {"7:v7"}})
	if loc := r.Header.Get("Location"); r.StatusCode != 303 || loc != "/tf/devices/5?ok=added" {
		t.Errorf("one added: %d %q, want its page", r.StatusCode, loc)
	}
}

// Why (A3-007): four boxes of equal weight and no sentence that says where to start. The page leads with one line,
// the manual box is named for what it takes (an address), the lookup says what it finds, and the TasmoAdmin import,
// a one-time migration, is folded away once the fleet has devices (open while it is empty, when it may be the start).
func TestAddPageLeadsWithOneLineAndFoldsTheImport(t *testing.T) {
	_, fd := setupDiscovery(t)
	e := setupWith(t, func(d *Deps) {
		d.Discovery = fd
		d.Import = importer.New(importer.Options{Inventory: &checkingInv{}})
	})
	_, body := e.do(t, "GET", "/devices/new", "admin", nil)
	for _, want := range []string{`<h1>Add devices</h1>`, `<p class="pghead-sub">Devices announce themselves here. Not showing up? Scan your network or add one by address.</p>`,
		`<h2>Add by address`, `<label for="why-q">Find a device by address</label>`, `placeholder="192.168.1.50 or aa:bb:cc:dd:ee:ff"`} {
		if !strings.Contains(body, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	imp := body[strings.Index(body, `id="card-import"`):]
	if !strings.Contains(imp[:strings.Index(imp, `id="import"`)], `<details class="fold">`) {
		t.Errorf("with devices in the fleet the import is not a closed fold: %.600s", imp)
	}
	e.inv.devs = map[model.DeviceID]model.Device{}
	_, empty := e.do(t, "GET", "/devices/new", "admin", nil)
	if strings.Contains(between(empty, `id="card-import"`, `id="import"`), "<details") {
		t.Error("with an empty fleet the import is folded away")
	}
}

// Why (A3-004, A3-014): two sentences about how ignoring works stood above the table for everyone once one device was
// ignored, and with discovery off the banner and the empty state said the same thing twice. One line, only while the
// ignored devices are shown; the empty state points to the scan and leaves the "off" to the banner.
func TestOneSentenceForIgnoredAndForDiscoveryOff(t *testing.T) {
	e, fd := setupDiscovery(t)
	fd.ignored = []discovery.Proposal{{ID: 9, Version: "v9", Kind: discovery.KindNew, SeenAt: time.Now(), Device: model.Device{Name: "hidden-lamp", Address: "10.0.0.60", MAC: "aa:bb:cc:dd:ee:09"}}}
	const ignHelp = "Ignored devices stay hidden until they change or reappear after 30 days."
	if _, body := e.do(t, "GET", "/devices/new", "admin", nil); strings.Contains(body, ignHelp) || strings.Contains(body, "stays hidden while the data") {
		t.Error("the ignored help shows while the ignored devices are hidden")
	}
	if _, body := e.do(t, "GET", "/devices/new?ignored=1", "admin", nil); strings.Count(body, ignHelp) != 1 {
		t.Errorf("with Show ignored the one line is not there once")
	}
	off := setupWith(t, func(d *Deps) {
		d.Discovery = &fakeDiscovery{}
		d.MQTT = func() string { return "disabled" }
	})
	_, body := off.do(t, "GET", "/devices/new", "admin", nil)
	if n := strings.Count(body, "MQTT discovery is"); n != 1 {
		t.Errorf("discovery off is said %d times, want once (the banner)", n)
	}
	if !strings.Contains(body, "Nothing new yet. Scan your network below.") {
		t.Error("the empty state does not point to the scan")
	}
}

// Why (#1130, A3-008): "Web user" was a box that looked editable, carried no name and so sent nothing: a person who
// typed another user into it lost it silently. A value that cannot be edited is text. The one way to give another
// login is a closed fold that holds a real input.
func TestAddByAddressShowsWebUserAsText(t *testing.T) {
	e := setup(t)
	_, body := e.do(t, "GET", "/devices/new", "admin", nil)
	form := body[strings.Index(body, `<form class="add-manual"`):]
	form = form[:strings.Index(form, "</form>")]
	if strings.Contains(form, "readonly") {
		t.Errorf("a read-only input is back in the add form: %s", between(form, "readonly", ">"))
	}
	if !regexp.MustCompile(`(?s)Web user</span>\s*<span class="sf-ro mono">admin</span>`).MatchString(form) {
		t.Errorf("the web user is not shown as text: %s", form)
	}
	fold := regexp.MustCompile(`(?s)<details class="add-login"[^>]*>.*?</details>`).FindString(form)
	if fold == "" || strings.Contains(fold, " open") || !strings.Contains(fold, "<summary>Use other login</summary>") {
		t.Fatalf("Use other login is not a closed fold: %q", fold)
	}
	if tag := inputTag(t, fold, "http_user"); strings.Contains(tag, "readonly") || strings.Contains(tag, "disabled") {
		t.Errorf("the fold's input cannot be typed in: %s", tag)
	}
}

// Why (#1130): a user typed under "Use other login" is what the device is added with (and probed with), the fleet default
// password still fills an empty password for it, and a refused form shows the fold open with the user kept, so the
// person does not have to find it again.
func TestAddByAddressOtherLoginStoresTheUser(t *testing.T) {
	e := setupWith(t, func(d *Deps) { d.DefaultDevicePassword = func() string { return "fleet-fake-pw" } })
	_, page := e.do(t, "GET", "/devices/new", "admin", nil)
	field := regexp.MustCompile(`name="(http_user)"`).FindStringSubmatch(page) // the form's own name, not a literal of the handler
	if field == nil {
		t.Fatal("the add form offers no field for another web user")
	}
	e.pr.describe = model.Device{Name: "attic", MAC: "aa:bb:cc:dd:ee:01"}
	form := url.Values{"address": {"10.0.0.9"}, field[1]: {"  tech "}, "use_default_password": {"1"}}
	if r, _ := e.do(t, "POST", "/devices/new", "admin", form); r.StatusCode != 303 {
		t.Fatalf("status %d", r.StatusCode)
	}
	if d := e.inv.last; d.HTTPUser != "tech" || d.HTTPPassword != "fleet-fake-pw" || d.Name != "attic" {
		t.Errorf("stored user %q password %q name %q: the user must survive the probe and keep the default password", d.HTTPUser, d.HTTPPassword, d.Name)
	}
	form.Set("address", "attic heater") // refused before anything is probed or stored
	r, body := e.do(t, "POST", "/devices/new", "admin", form)
	if r.StatusCode != 422 || !strings.Contains(body, `<details class="add-login" open>`) || !strings.Contains(inputTag(t, body, "http_user"), `value="tech"`) {
		t.Errorf("a refused form must show the fold open with the user: %d %s", r.StatusCode, between(body, `<details class="add-login"`, "</details>"))
	}
	// One "Web user" is visible: the open fold has its own field, so the fixed "admin" text must not stand beside "tech".
	if strings.Contains(body, `<span class="sf-ro mono">admin</span>`) {
		t.Errorf("the page states Web user admin and shows the field holding tech: %s", between(body, `<form class="add-manual"`, "Use other login"))
	}
}
