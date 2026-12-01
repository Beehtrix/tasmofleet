package web

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/hellwand/tasmofleet/internal/model"
	"github.com/hellwand/tasmofleet/internal/restore"
)

// listFails is an inventory whose List fails: the replace refusal looks the other device up there, and a failed
// read must leave the banner without a link instead of breaking the page.
type listFails struct{ *fakeInv }

func (listFails) List(context.Context) ([]model.Device, error) {
	return nil, errors.New("inventory is down")
}

// replaceEnvWith is newAdminEnv with more inventory entries (the device at the address the refusal names).
func replaceEnvWith(t *testing.T, others ...model.Device) (*env, *replRestore) {
	t.Helper()
	e, _, rr := newAdminEnv(t)
	e.inv.mu.Lock()
	for _, d := range others {
		e.inv.devs[d.ID] = d
	}
	e.inv.mu.Unlock()
	return e, rr
}

const stepsFormOpen = `<form id="rp-pick"`

// Why (#1122, A2-033): the four "what comes along" boxes sat in a card beside the form, so the person read the
// form, then a second card, then the first one again. One card, three steps in reading order: the address, what is
// copied, the preview button. The boxes are information (disabled and nameless: the restore always writes the whole
// backup), so they stay out of the post; the page says so in a line instead of a hover text.
func TestReplaceIsOneCardWithThreeStepsAndTheChoicesInsideTheForm(t *testing.T) {
	e, _ := replaceEnvWith(t)
	_, body := e.do(t, "GET", "/devices/1/replace", "admin", nil)
	form := sliceFrom(t, body, stepsFormOpen, `</form>`)
	boxes := regexp.MustCompile(`<input[^>]*type="checkbox"[^>]*>`).FindAllString(form, -1)
	if len(boxes) != 4 {
		t.Fatalf("the form holds %d checkboxes, want the four copy options:\n%s", len(boxes), form)
	}
	for _, b := range boxes {
		if !strings.Contains(b, "disabled") || !strings.Contains(b, "checked") || strings.Contains(b, "name=") {
			t.Errorf("a copy option must be a checked, disabled box without a name (it is information, not a field): %s", b)
		}
	}
	text := visibleText(form)
	for _, want := range []string{"Copy name, topic and MQTT settings", "Copy rules and timers", "Copy Wi-Fi name and password", "Keep this device’s history",
		"These always come along."} {
		if !strings.Contains(text, want) {
			t.Errorf("the form lacks %q: %s", want, text)
		}
	}
	at := -1
	for _, step := range []string{"New device’s address", "What to copy", "Preview"} {
		i := strings.Index(text, step)
		if i < 0 || i < at {
			t.Fatalf("step %q missing or out of order in: %s", step, text)
		}
		at = i
	}
	if !strings.Contains(form, `placeholder="192.168.1.51"`) {
		t.Error("the address field has no example")
	}
	for _, gone := range []string{"What comes along", "Copy rules, timers and PowerOnState"} {
		if strings.Contains(body, gone) {
			t.Errorf("the side card %q is back", gone)
		}
	}
	if strings.Count(body, `type="checkbox" checked disabled`) != 4 {
		t.Error("the four boxes are drawn once")
	}
}

// Why (#1122): the rule that the old device must stay off was a grey note and a second sentence in the warning, so it
// was said twice and in the quietest type. It is said once per page, in bold, above the button that acts on it:
// above Preview while the person picks, above Start replacement once the preview is shown. The other two
// disclosures of the warning (the old passwords come back, the upload is plain HTTP) are not the rule and stay in
// the Start card, because they are what the person agrees to.
func TestReplaceSaysTheOldDeviceRuleOnceInBoldAboveTheButton(t *testing.T) {
	e, rr := replaceEnvWith(t)
	bold := regexp.MustCompile(`<strong[^>]*>[^<]*must stay switched off`)
	check := func(name, body, button string) {
		t.Helper()
		if n := strings.Count(visibleText(body), "must stay switched off"); n != 1 {
			t.Errorf("%s: the rule appears %d times, want once", name, n)
		}
		loc := bold.FindStringIndex(body)
		if loc == nil {
			t.Errorf("%s: the rule is not in bold", name)
			return
		}
		if b := strings.Index(body, button); b < 0 || loc[0] > b {
			t.Errorf("%s: the rule must come before %q", name, button)
		}
	}
	_, start := e.do(t, "GET", "/devices/1/replace", "admin", nil)
	check("start", start, "Preview what’s copied")
	rr.prevErr = restore.ErrFamilyMismatch
	_, refused := e.do(t, "GET", "/devices/1/replace/preview?address=10.0.0.9", "admin", nil)
	check("refused", refused, "Preview what’s copied")
	rr.prevErr = nil
	_, preview := e.do(t, "GET", "/devices/1/replace/preview?address=10.0.0.9", "admin", nil)
	check("preview", preview, "Start replacement…")
	seen := visibleText(preview)
	for _, want := range []string{"The old credentials come back on the new device", "The upload is plain HTTP on your device network"} {
		if !strings.Contains(seen, want) {
			t.Errorf("the preview lost the disclosure %q", want)
		}
	}
	if strings.Count(preview, `type="checkbox" checked disabled`) != 0 || !strings.Contains(preview, "Copied to the new device") {
		t.Error("the preview points at Copied to the new device instead of repeating the four boxes")
	}
}

type refusalCase struct {
	err        error
	action     string // the banner's one action, "" for none
	href       string
	mustSay    string
	mustNotSay string
}

// Why (#1122, A2-035): a refusal pushed the form down inside its card and named a page ("Backups") or a device it
// did not link, and it said "config dump", a word that is on no page. The banner comes before the card stacks, has at
// most one action, and says "older backup". It reads the same on the preview (GET) and on the post that starts the
// replacement (the backup may change between the two).
func TestReplaceRefusalIsABannerAboveTheCardWithOneLink(t *testing.T) {
	e, rr := replaceEnvWith(t, model.Device{ID: 3, Name: "porch", Address: "10.0.0.9"})
	cases := []refusalCase{
		{restore.ErrNewerBackup, "Open Backups", "/tf/devices/1/backups", "older backup", "config dump"},
		{restore.ErrNoBackup, "Open Backups", "/tf/devices/1/backups", "has no backup", "config dump"},
		{restore.ErrNotDump, "Open Backups", "/tf/devices/1/backups", "own backups", "config dump"},
		{restore.ErrCandidateIsOld, "Open Backups", "/tf/devices/1/backups", "Restore", "config dump"},
		{restore.ErrCandidateBound, "Open the entry at this address", "/tf/devices/3", "TasmoFleet has “porch” at this address", ""},
		{restore.ErrOldReachable, "", "", "still answers", ""},
	}
	for _, c := range cases {
		for _, via := range []string{"preview", "post"} {
			rr.prevErr, rr.startErr = nil, nil
			var body string
			if via == "preview" {
				rr.prevErr = errors.Join(c.err, errors.New("dial tcp 10.1.2.3: secret-detail"))
				_, body = e.do(t, "GET", "/devices/1/replace/preview?address=10.0.0.9", "admin", nil)
			} else {
				rr.startErr = errors.Join(c.err, errors.New("dial tcp 10.1.2.3: secret-detail"))
				_, body = e.do(t, "POST", "/devices/1/replace", "admin", url.Values{"address": {"10.0.0.9"}, "confirm": {"1"}})
			}
			name := via + " " + c.err.Error()
			banner := sliceFrom(t, body, `<div class="banner`, `<div class="cstack`)
			if at, stacks := strings.Index(body, `<div class="banner`), strings.Index(body, `<div class="cstack`); at < 0 || stacks < 0 || at > stacks {
				t.Errorf("%s: the refusal must be a banner before the card stacks:\n%s", name, body)
			}
			if strings.Contains(sliceFrom(t, body, `<section class="rp-card`, `</section>`), c.mustSay) {
				t.Errorf("%s: the refusal is still inside the card", name)
			}
			if !strings.Contains(visibleText(banner), c.mustSay) || strings.Contains(body, "secret-detail") {
				t.Errorf("%s: banner %q lacks %q or leaks the device error", name, visibleText(banner), c.mustSay)
			}
			if c.mustNotSay != "" && strings.Contains(visibleText(body), c.mustNotSay) {
				t.Errorf("%s: the page says %q", name, c.mustNotSay)
			}
			links := regexp.MustCompile(`<a [^>]*href="([^"]*)"[^>]*>([^<]*)</a>`).FindAllStringSubmatch(banner, -1)
			switch {
			case c.action == "" && len(links) != 0:
				t.Errorf("%s: no link expected, got %v", name, links)
			case c.action != "" && (len(links) != 1 || links[0][1] != c.href || strings.TrimSpace(links[0][2]) != c.action):
				t.Errorf("%s: want one link %q to %s, got %v", name, c.action, c.href, links)
			}
		}
	}
}

// Why (#1122): the link to "the other device" is a literal match of address and port against the inventory, nothing
// more (restore decides by MAC first and tells web nothing). A match it is not sure of must not become a link: it
// would send the person to a device TasmoFleet only guessed was the one in the way. It is display only; the request
// that was posted is never changed by it.
func TestReplaceBoundLinkNeedsExactlyOneLiteralMatch(t *testing.T) {
	porch := func(id model.DeviceID, addr string, port int) model.Device {
		return model.Device{ID: id, Name: "dev" + string(rune('a'+id)), Address: addr, Port: port}
	}
	cases := map[string][]model.Device{
		"no entry at the address":     nil,
		"two entries at the address":  {porch(3, "10.0.0.9", 0), porch(4, "10.0.0.9", 80)},
		"another port":                {porch(3, "10.0.0.9", 8080)},
		"a longer address":            {porch(3, "10.0.0.90", 0)},
		"a dns name for the same ip":  {porch(3, "porch.lan", 0)},
		"the device being replaced":   {},
		"only the old device matches": {},
	}
	for name, others := range cases {
		e, rr := replaceEnvWith(t, others...)
		rr.prevErr = restore.ErrCandidateBound
		addr := "10.0.0.9"
		if name == "the device being replaced" || name == "only the old device matches" {
			addr = "10.0.0.1" // the old device's own address
		}
		resp, body := e.do(t, "GET", "/devices/1/replace/preview?address="+addr, "admin", nil)
		if resp.StatusCode != 422 || strings.Contains(body, "Open the entry at this address") || strings.Contains(visibleText(body), "TasmoFleet has") {
			t.Errorf("%s: want a refusal without a link: %d\n%s", name, resp.StatusCode, visibleText(body))
		}
		if !strings.Contains(visibleText(body), "already belongs to an entry") {
			t.Errorf("%s: the refusal lost its sentence", name)
		}
	}
	// a failed read of the inventory: the refusal stays, without a link
	e, _, rr := newAdminEnv(t)
	e2 := setupWith(t, func(d *Deps) {
		d.Inventory = listFails{d.Inventory.(*fakeInv)}
		d.Backups = e.bk
		d.Restore = rr
	})
	rr.prevErr = restore.ErrCandidateBound
	resp, body := e2.do(t, "GET", "/devices/1/replace/preview?address=10.0.0.9", "admin", nil)
	if resp.StatusCode != 422 || strings.Contains(body, "Open the entry at this address") || !strings.Contains(visibleText(body), "already belongs to an entry") {
		t.Errorf("failed List: %d\n%s", resp.StatusCode, visibleText(body))
	}
}

// Why (#1122, A2-035): "config dump" is the code's word. A person finds "backups" on the Backups tab.
func TestReplaceRefusalsNeverSayConfigDump(t *testing.T) {
	e, rr := replaceEnvWith(t)
	for _, err := range []error{restore.ErrNoBackup, restore.ErrNotDump, restore.ErrNewerBackup} {
		rr.prevErr = err
		_, body := e.do(t, "GET", "/devices/1/replace/preview?address=10.0.0.9", "admin", nil)
		if strings.Contains(visibleText(body), "config dump") {
			t.Errorf("%v: the refusal says config dump", err)
		}
	}
	rr.prevErr = restore.ErrNewerBackup
	_, body := e.do(t, "GET", "/devices/1/replace/preview?address=10.0.0.9", "admin", nil)
	if !strings.Contains(visibleText(body), "older backup") {
		t.Error("the newer-backup refusal must say older backup")
	}
}

// Why (#1122): restore refuses by MAC first, the banner looks up by address. When a known board X moved to an address
// where a stale entry Y is stored, "That device" is X and the entry found is Y. The button must claim the address
// only, so nobody edits or deletes Y believing it is the board that answered.
func TestReplaceBoundButtonClaimsTheAddressNotTheDevice(t *testing.T) {
	e, rr := replaceEnvWith(t,
		model.Device{ID: 21, Name: "boardx", Address: "10.0.0.50"},
		model.Device{ID: 22, Name: "stale-y", Address: "10.0.0.51"})
	rr.prevErr = restore.ErrCandidateBound
	_, body := e.do(t, "GET", "/devices/1/replace/preview?address=10.0.0.51", "admin", nil)
	if strings.Contains(body, "Open that device") {
		t.Error("the button claims the entry is that device")
	}
	banner := sliceFrom(t, body, `<div class="banner`, `<div class="cstack`)
	if !strings.Contains(banner, "Open the entry at this address") || !strings.Contains(banner, "/tf/devices/22") {
		t.Errorf("want the address-scoped button to the entry at the address:\n%s", banner)
	}
}

// Why (#1122): step 2 says what always comes along, and the preview must name the backup that is put on the device.
// The Backup row was empty (the row carries a time and a tail, the box drew only its value), so the list the page
// points at did not say which backup or Tasmota version moves.
func TestReplacePreviewNamesTheBackupAndItsVersion(t *testing.T) {
	e, _ := replaceEnvWith(t)
	_, body := e.do(t, "GET", "/devices/1/replace/preview?address=10.0.0.9", "admin", nil)
	box := sliceFrom(t, body, `Copied to the new device`, `</section>`)
	row := regexp.MustCompile(`<span>Backup</span><span[^>]*>(.*?)</span>\s*</div>`).FindStringSubmatch(box)
	if row == nil {
		t.Fatalf("no Backup row:\n%s", box)
	}
	if !strings.Contains(row[1], "<time") || !strings.Contains(visibleText(row[1]), "Tasmota ") {
		t.Errorf("the Backup row is %q: it needs the backup's time and its Tasmota version", row[1])
	}
}
