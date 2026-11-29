package web

import (
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hellwand/tasmofleet/internal/model"
	"github.com/hellwand/tasmofleet/internal/policy"
	"github.com/hellwand/tasmofleet/internal/snapshot"
	"github.com/hellwand/tasmofleet/internal/transport"
)

// Simple mode (#1051), part 1: the views can hide what an everyday user does not need, and nothing sets the mode
// yet. Every test here flips one switch on one running server and reads the same page in both modes, so each one
// says what Simple leaves out AND that Full is unchanged: the mode only hides, it never changes data, routes or
// permissions.

// deviating is dashFleet's policy with a second deviation: the online "desk" differs from TelePeriod 300 as well. The
// fleet's kitchen has an address change waiting, so the dashboard lists it as that, never as a policy deviation; the
// desk is a device that is listed for its policy deviation only.
func deviating(d *Deps) {
	rule := policy.Rule{Command: "TelePeriod", Want: "300"}
	d.Policy = &fakePolicy{rep: PolicyReport{Findings: []policy.Finding{{DeviceID: 1, Rule: rule, Have: "60"}, {DeviceID: 6, Rule: rule, Have: "60"}}}}
}

// simpleSwitch is the mode a test server runs in, flipped between requests.
func simpleSwitch(d *Deps, simple *atomic.Bool) { d.SimpleMode = simple.Load }

// Why (#1051): a person who never writes a policy must not meet its numbers on the dashboard. The policy tile and
// the "Differs from policy" group are gone in Simple, and so is the device that was listed only for that reason,
// so the heading count (which counts what the card lists) agrees with the card. Offline and the other groups
// stay: Simple hides policy, it does not hide trouble.
func TestSimpleDashboardHidesPolicy(t *testing.T) {
	var simple atomic.Bool
	e, _ := dashFleet(t, func(d *Deps) { deviating(d); simpleSwitch(d, &simple) })
	headCount := regexp.MustCompile(`Needs attention \((\d+)\)`)
	count := func(body string) int {
		m := headCount.FindStringSubmatch(body)
		if m == nil {
			t.Fatalf("no Needs attention heading with a count:\n%s", body)
		}
		n := 0
		for _, c := range m[1] {
			n = n*10 + int(c-'0')
		}
		return n
	}

	_, full := e.do(t, "GET", "/", "admin", nil)
	for _, want := range []string{`>Differs from policy</span>`, `>Differs from policy</h3>`, `href="/tf/devices?chip=noncompliant"`} {
		if !strings.Contains(full, want) {
			t.Errorf("Full dashboard lost %q", want)
		}
	}
	simple.Store(true)
	_, got := e.do(t, "GET", "/", "admin", nil)
	for _, gone := range []string{"Differs from policy", "chip=noncompliant", "policy deviation"} {
		if strings.Contains(got, gone) {
			t.Errorf("the Simple dashboard still shows %q", gone)
		}
	}
	for _, kept := range []string{`>Offline</h3>`, `>Online</span>`, `>Update available</span>`} {
		if !strings.Contains(full, kept) || !strings.Contains(got, kept) {
			t.Errorf("Simple must keep %q (full has it: %v)", kept, strings.Contains(full, kept))
		}
	}
	if f, s := count(full), count(got); s != f-1 {
		t.Errorf("heading count: Full %d, Simple %d; Simple must drop exactly the device listed only for its policy deviation", f, s)
	}
}

// Why (#1051): the dashboard's empty text says what was checked. In Simple the policy is not shown, so a fleet whose
// only issue is a policy deviation has an empty list, and "follows the policy" would then be false while a device
// still deviates: the text must not claim it. Full keeps its sentence, and lists the deviation.
func TestSimpleDashboardEmptyTextDoesNotClaimPolicy(t *testing.T) {
	var simple atomic.Bool
	e := setupWith(t, func(d *Deps) {
		simpleSwitch(d, &simple)
		d.Policy = &fakePolicy{rep: PolicyReport{Findings: []policy.Finding{{DeviceID: 1, Rule: policy.Rule{Command: "TelePeriod", Want: "300"}, Have: "60"}}}}
	})
	e.health[2] = model.Health{DeviceID: 2, State: model.HealthOnline, LastSeen: time.Now()}

	_, full := e.do(t, "GET", "/", "admin", nil)
	if !strings.Contains(full, ">Differs from policy</h3>") || strings.Contains(full, "Nothing needs attention") {
		t.Errorf("Full: the policy deviation must be listed and the empty text absent:\n%s", full)
	}
	simple.Store(true)
	_, got := e.do(t, "GET", "/", "admin", nil)
	if !strings.Contains(got, "Nothing needs attention: every device answers.") {
		t.Errorf("Simple: want the empty text without the policy; got:\n%s", got)
	}
	if strings.Contains(got, "follows the policy") {
		t.Error("Simple claims every device follows the policy while one deviates")
	}
	e2 := setupWith(t, func(d *Deps) { d.Policy = &fakePolicy{} })
	e2.health[2] = model.Health{DeviceID: 2, State: model.HealthOnline, LastSeen: time.Now()}
	if _, okFull := e2.do(t, "GET", "/", "admin", nil); !strings.Contains(okFull, "every device answers and follows the policy.") {
		t.Error("Full lost its empty text")
	}
}

// Why (#1051): the device list's "off policy" badge and its "Differs from policy" chip are policy words, so Simple
// leaves them out, in the table and in the phone cards (one rule, rowsData.devs). The filter itself is data: a
// bookmarked ?chip=noncompliant keeps filtering to the same devices in both modes (the mode only hides).
func TestSimpleDeviceListHidesPolicyBadgeAndChip(t *testing.T) {
	var simple atomic.Bool
	e, _ := dashFleet(t, func(d *Deps) { deviating(d); simpleSwitch(d, &simple) })
	ids := regexp.MustCompile(`<tr data-id="(\d+)"`) // the devices the table lists, in order
	listed := func(body string) string {
		var out []string
		for _, m := range ids.FindAllStringSubmatch(body, -1) {
			out = append(out, m[1])
		}
		return strings.Join(out, ",")
	}

	_, full := e.do(t, "GET", "/devices", "admin", nil)
	if n := strings.Count(full, "1 off policy"); n != 4 { // two devices, each in the table and as a phone card
		t.Errorf("Full list shows the badge %d times, want 4 (two devices, table and card)", n)
	}
	if !strings.Contains(full, `<span class="chip-l">Differs from policy</span>`) {
		t.Error("Full list lost its Differs from policy chip")
	}
	_, fullFiltered := e.do(t, "GET", "/devices?chip=noncompliant", "admin", nil)

	simple.Store(true)
	_, got := e.do(t, "GET", "/devices", "admin", nil)
	for _, gone := range []string{"off policy", "dv-devs", "Differs from policy"} {
		if strings.Contains(got, gone) {
			t.Errorf("the Simple device list still shows %q", gone)
		}
	}
	for _, kept := range []string{`<span class="chip-l">Update available</span>`, ">kitchen</a>"} {
		if !strings.Contains(got, kept) {
			t.Errorf("the Simple device list lost %q", kept)
		}
	}
	_, simpleFiltered := e.do(t, "GET", "/devices?chip=noncompliant", "admin", nil)
	if listed(simpleFiltered) != listed(fullFiltered) || listed(fullFiltered) != "6,1" {
		t.Errorf("?chip=noncompliant must list the same devices in both modes (desk and kitchen): full %q, simple %q", listed(fullFiltered), listed(simpleFiltered))
	}
	// The filter is on but the chip is not offered: a narrowed list with no reason on screen. The chip stays while it
	// is on, Current, so the person sees why the list is short; All is the way back.
	if !strings.Contains(simpleFiltered, `href="/tf/devices?chip=noncompliant&amp;dir=asc&amp;sort=name" aria-current="page"><span class="chip-l">Differs from policy</span>`) {
		t.Error("Simple with ?chip=noncompliant shows no current Differs from policy chip: the filter is invisible")
	}
}

// policyDevice is a policy report in which rule TelePeriod applies to device 1, which has 60 where 300 is wanted.
func policyDevice() *fakePolicy {
	rule := policy.Rule{Command: "TelePeriod", Want: "300"}
	return &fakePolicy{rep: PolicyReport{
		Rules:    []policy.Rule{rule},
		Findings: []policy.Finding{{DeviceID: 1, Rule: rule, Have: "60"}},
		Outcomes: []policy.Outcome{{DeviceID: 1, RuleIndex: 0, RuleID: rule.ID, Kind: policy.OutcomeDeviate, Have: "60"}},
	}}
}

// Why (#1051): the device page in Simple has no Policy tile (and so no Make compliant), no "Policy expects ..." under
// a setting, and no path folds of the Connection card, which are a network engineer's view. The card's address block
// (Address, IP, Open web UI, #1204) stays: a person must still find the device. The live refresh follows the page
// (no pathsLive), or the folds would reappear a few seconds after the page loaded.
func TestSimpleDevicePageHidesPolicyAndPaths(t *testing.T) {
	var simple atomic.Bool
	now := time.Now()
	e := setupWith(t, func(d *Deps) {
		simpleSwitch(d, &simple)
		d.Policy = policyDevice()
		d.PolicyFix = &fakeFix{}
		d.Settings = &fakeSettings{values: map[string]string{"TelePeriod": "60", "Hostname": "lamp-1"}}
		withFacts(fakeFacts{f: map[model.DeviceID]transport.Facts{1: mqttFacts(now, model.MQTTPasswordNone)}})(d)
	})
	const (
		tile  = `data-tile="policy"`
		folds = `id="devpaths-facts"`
		addr  = `id="devpaths-addr"`
		hint  = "Policy expects 300."
	)
	for _, path := range []string{"/devices/1", "/devices/1/live"} {
		_, full := e.do(t, "GET", path, "admin", nil, "HX-Request", "true")
		if !strings.Contains(full, tile) || !strings.Contains(full, folds) {
			t.Fatalf("Full %s lost the policy tile or the path folds (the test would prove nothing)", path)
		}
	}
	_, form := e.do(t, "GET", "/devices/1/settings/form", "admin", nil)
	if !strings.Contains(form, hint) {
		t.Fatal("Full settings form lost the policy hint (the test would prove nothing)")
	}

	simple.Store(true)
	for _, path := range []string{"/devices/1", "/devices/1/live"} {
		_, got := e.do(t, "GET", path, "admin", nil, "HX-Request", "true")
		for _, gone := range []string{tile, "Make compliant", folds, `id="devpaths-actions"`, `id="devpaths-facts-sum"`, "Differs from policy"} {
			if strings.Contains(got, gone) {
				t.Errorf("the Simple %s still shows %q", path, gone)
			}
		}
	}
	_, page := e.do(t, "GET", "/devices/1", "admin", nil)
	if !strings.Contains(page, addr) || !strings.Contains(page, `<h2 id="dc-paths">Connection</h2>`) {
		t.Error("the Simple device page lost the Connection card's address block")
	}
	for _, path := range []string{"/devices/1/settings/form", "/devices/1/settings"} {
		_, got := e.do(t, "GET", path, "admin", nil)
		if strings.Contains(got, "Policy expects") {
			t.Errorf("the Simple %s still says what the policy expects", path)
		}
	}
	// The reasons the tabs and buttons give come from the real paths, not from the card: hiding the card must not
	// change what a blocked button says.
	simple.Store(false)
	_, fullPage := e.do(t, "GET", "/devices/1", "admin", nil)
	simple.Store(true)
	if btn := buttonTag(page, "Back up"); btn != buttonTag(fullPage, "Back up") {
		t.Errorf("Simple changed the Back up button:\nfull:   %s\nsimple: %s", buttonTag(fullPage, "Back up"), btn)
	}
}

// Why (#1051): the mode hides menu entries, it does not close pages. A bookmarked or typed address must work in
// Simple exactly as in Full, with the same permission (an operator still gets 403 on the audit log): if the mode
// ever answered 404 or 403 itself, a person who switched back and forth would lose pages and an attacker could
// not tell the mode from the role. The menu is the only difference.
func TestSimpleHiddenPagesStillOpen(t *testing.T) {
	var simple atomic.Bool
	dir := t.TempDir()
	e, _, _, _ := sysEnvFull(t, true, func(d *Deps) {
		simpleSwitch(d, &simple)
		d.Policy = policyDevice()
		d.Snapshots, d.BackupFleet = snapshot.New(snapSource{}, dir), &fakeFleet{}
	})
	pages := []struct{ path, role string }{
		{"/policy", "admin"}, {"/policy", "operator"}, {"/audit", "admin"}, {"/audit", "operator"}, {"/settings/system/snapshots", "admin"},
	}
	statusOf := func() []int {
		var out []int
		for _, p := range pages {
			r, _ := e.do(t, "GET", p.path, p.role, nil)
			out = append(out, r.StatusCode)
		}
		return out
	}
	full := statusOf()
	simple.Store(true)
	got := statusOf()
	for i, p := range pages {
		if got[i] != full[i] {
			t.Errorf("GET %s as %s: Simple answers %d, Full %d", p.path, p.role, got[i], full[i])
		}
	}
	if want := []int{200, 200, 200, 403, 200}; !slices.Equal(full, want) {
		t.Errorf("Full statuses %v, want %v (the test would prove nothing)", full, want)
	}
	// ... while the menu on those very pages no longer offers them.
	_, body := e.do(t, "GET", "/audit", "admin", nil)
	for _, link := range []string{`href="/tf/policy"`, `href="/tf/audit"`, `href="/tf/settings/system/snapshots"`} {
		if strings.Contains(body, link) {
			t.Errorf("the Simple menu offers %s", link)
		}
	}
}
