package web

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/hellwand/tasmofleet/internal/model"
	"github.com/hellwand/tasmofleet/internal/sysconfig"
	"github.com/hellwand/tasmofleet/internal/transport"
)

// pwDev is one device of the grouped card's fleet: the stored device, the reason the learner gives, and the facts
// the transport knows of it.
type pwDev struct {
	dev       model.Device
	gap       PasswordGap
	httpOK    bool   // HTTP reaches it (the default of mqttFacts is: it does not)
	unusable  string // the facts' word that no value can be sent
	elsewhere bool   // not on TasmoFleet's broker
}

// pwGroupsEnv is the settings service with the given devices on it (ids from 21 up; the base fixture's devices have
// no facts and stay off the card).
func pwGroupsEnv(t *testing.T, devs []pwDev) (*env, *sysconfig.Service) {
	t.Helper()
	facts := fakeFacts{f: map[model.DeviceID]transport.Facts{}}
	fleet := &fakePWFleet{gaps: map[model.DeviceID]PasswordGap{}}
	e, svc, _, _ := sysEnvFull(t, true, func(d *Deps) {
		inv := d.Inventory.(*fakeInv)
		for i, pd := range devs {
			dev := pd.dev
			dev.ID = model.DeviceID(21 + i)
			if dev.Name == "" {
				dev.Name = "dev-" + strconv.Itoa(int(dev.ID))
			}
			dev.Address = "10.0.1." + strconv.Itoa(int(dev.ID))
			inv.devs[dev.ID] = dev
			f := mqttFacts(pwNow, dev.MQTTPasswordMode)
			f.Password.BadAt = dev.MQTTPasswordBadAt
			f.Password.Unusable = pd.unusable
			f.MQTT.Ours = !pd.elsewhere
			f.MQTT.Topic = strings.ToLower(dev.Name)
			if pd.httpOK {
				f.HTTP = transport.HTTPState{State: transport.HTTPOK}
			}
			facts.f[dev.ID] = f
			fleet.gaps[dev.ID] = pd.gap
		}
		fleet.inv = inv
		d.Transport = facts
		d.PasswordTest = &fakePWTester{}
		d.PasswordFleet = fleet
		d.MQTTPasswords = &fakeMQTTPW{inv: inv}
	})
	return e, svc
}

// pwSeededFleet is ten devices on the broker, one off it: five without a password (two that a backup will teach, one
// reached over MQTT only, one with a .dmp backup only, one that has its password pending), one from a backup, and
// four that a person entered (one refused, one that works, one never tested, one unusable). Every password value is
// a marker the page must never show.
func pwSeededFleet() []pwDev {
	own := func(name string, extra func(*model.Device)) model.Device {
		d := model.Device{Name: name, MQTTPasswordMode: model.MQTTPasswordOwn, MQTTPassword: "marker-secret-" + name, MQTTPasswordSetAt: pwNow.Add(-3 * 3600e9)}
		if extra != nil {
			extra(&d)
		}
		return d
	}
	return []pwDev{
		{dev: model.Device{Name: "nb-one"}, gap: GapNoBackup, httpOK: true},
		{dev: model.Device{Name: "nb-two"}, gap: GapNoBackup, httpOK: true},
		{dev: model.Device{Name: "mqtt-only"}, gap: GapNoBackup},
		{dev: model.Device{Name: "dmp"}, gap: GapDmpOnly, httpOK: true},
		{dev: model.Device{Name: "pending"}, gap: GapPending, httpOK: true},
		{dev: model.Device{Name: "from-backup", MQTTPasswordMode: model.MQTTPasswordBroker, MQTTPasswordSource: model.MQTTPasswordFromBackup, MQTTPasswordSetAt: pwNow.Add(-9 * 3600e9)}},
		{dev: own("refused", func(d *model.Device) { d.MQTTPasswordBadAt = pwNow.Add(-60e9) })},
		{dev: own("works", func(d *model.Device) { d.MQTTPasswordOKAt = pwNow.Add(-3600e9) })},
		{dev: own("untested", nil)},
		{dev: model.Device{Name: "unusable", MQTTPasswordMode: model.MQTTPasswordBroker}, unusable: "TasmoFleet has no broker password configured"},
		{dev: model.Device{Name: "zigbee"}, elsewhere: true},
	}
}

// pwGroupHTML is one group of the card: its tag (a div of open rows, or details), whether the details start open, its
// sentence and its block of HTML.
type pwGroupHTML struct {
	Key, Tag, Sentence, Block string
	Open                      bool
}

var pwGroupRe = regexp.MustCompile(`<(div|details)([^>]*?) data-pw-group="([a-z]+)"([^>]*)>`)

// pwGroupsOf cuts the groups out of the card of the page, in the order they are drawn.
func pwGroupsOf(t *testing.T, page string) []pwGroupHTML {
	t.Helper()
	card := page[strings.Index(page, `id="card-devicepasswords"`):]
	end := strings.Index(card, "Updated after every backup")
	if end < 0 {
		t.Fatal("the card has no closing note")
	}
	card = card[:end]
	locs := pwGroupRe.FindAllStringSubmatchIndex(card, -1)
	var out []pwGroupHTML
	for i, loc := range locs {
		stop := len(card)
		if i+1 < len(locs) {
			stop = locs[i+1][0]
		}
		g := pwGroupHTML{Tag: card[loc[2]:loc[3]], Key: card[loc[6]:loc[7]], Block: card[loc[0]:stop]}
		g.Open = strings.Contains(card[loc[0]:loc[1]], " open")
		sent := regexp.MustCompile(`(?s)<(?:summary|h3)[^>]*>(.*?)</(?:summary|h3)>`).FindStringSubmatch(g.Block)
		if sent != nil {
			g.Sentence = strings.TrimSpace(htmlText(sent[1]))
		}
		out = append(out, g)
	}
	return out
}

func htmlText(s string) string {
	s = regexp.MustCompile(`<[^>]*>`).ReplaceAllString(s, "")
	return strings.NewReplacer("&#39;", "'", "&amp;", "&", "&lt;", "<", "&gt;", ">", "&#34;", `"`).Replace(s)
}

func pwGroupByKey(gs []pwGroupHTML, key string) *pwGroupHTML {
	for i := range gs {
		if gs[i].Key == key {
			return &gs[i]
		}
	}
	return nil
}

// Why (#1117): 55 identical rows of "No backup yet" hid the few devices whose password needs a person. The card says
// each reason once, with the count, and draws a device as an open row only where the administrator has to act: a
// reason that resolves by itself (the first backup, a backup that is taken in a moment) is a closed fold of names.
// A classification that flips silently would hide a device that needs help, or bring the wall of rows back.
func TestPasswordCardGroupsDevicesByReasonAndOpensOnlyWhatNeedsAnAction(t *testing.T) {
	e, _ := pwGroupsEnv(t, pwSeededFleet())
	_, page := e.do(t, "GET", "/settings/system?tab=mqtt", "admin", nil)
	gs := pwGroupsOf(t, page)

	want := []struct {
		key, sentence string
		action        bool
		names         []string
	}{
		{"mqttonly", "1 device is reached only over MQTT, so no backup can bring its password: enter it, or use the broker password.", true, []string{"mqtt-only"}},
		{"dmponly", "1 device has its newest backup as a .dmp file only, without a decoded copy to read the password from.", true, []string{"dmp"}},
		{"refused", "1 device refused its password, so backups and restores over MQTT are off for it: enter the device's own password.", true, []string{"refused"}},
		{"unusable", "1 device has a password TasmoFleet cannot send.", true, []string{"unusable"}},
		{"nobackup", "2 devices have no backup yet, so their password is read after the first backup.", false, []string{"nb-one", "nb-two"}},
		{"pending", "1 device has a backup with its password; it is taken in a moment.", false, []string{"pending"}},
		{"nottested", "1 device has a password it has not accepted yet. The next backup over MQTT tests it, or open the device and press Test.", false, []string{"untested"}},
		{"works", "2 devices have a password that works.", false, []string{"from-backup", "works"}},
	}
	if len(gs) != len(want) {
		t.Fatalf("%d groups, want %d: %+v", len(gs), len(want), gs)
	}
	for i, w := range want {
		g := gs[i]
		if g.Key != w.key {
			t.Errorf("group %d is %q, want %q (action groups first, then the folds)", i, g.Key, w.key)
			continue
		}
		if g.Sentence != w.sentence {
			t.Errorf("%s: sentence %q, want %q", w.key, g.Sentence, w.sentence)
		}
		for _, n := range w.names {
			if !strings.Contains(g.Block, ">"+n+"<") {
				t.Errorf("%s: the group does not name %s", w.key, n)
			}
		}
		if got := strings.Count(g.Block, `class="sys-store-name"`); got != len(w.names) {
			t.Errorf("%s: %d device links, want %d", w.key, got, len(w.names))
		}
		if w.action {
			if g.Tag != "div" || strings.Contains(g.Block, "<details") {
				t.Errorf("%s needs an action and must be open rows, got <%s>", w.key, g.Tag)
			}
			if got := strings.Count(g.Block, ">Enter password<"); got != len(w.names) {
				t.Errorf("%s: %d Enter password links, want %d", w.key, got, len(w.names))
			}
		} else {
			if g.Tag != "details" || g.Open {
				t.Errorf("%s resolves on its own and must be a closed fold, got <%s> open=%v", w.key, g.Tag, g.Open)
			}
			if strings.Contains(g.Block, "Enter password") {
				t.Errorf("%s: a folded group has no row action", w.key)
			}
		}
	}
	// the open rows point at the edit form of exactly that device
	if g := pwGroupByKey(gs, "mqttonly"); g == nil || !strings.Contains(g.Block, `href="/tf/devices/23/edit"`) {
		t.Error("the Enter password link of mqtt-only does not open its edit form")
	}
	// Safety rule 4: reasons, words and dates only; never a value, a length or a hint of one
	for _, not := range []string{"marker-secret", "fake-stored-pw", "zigbee"} {
		if strings.Contains(page, not) {
			t.Errorf("the page holds %q", not)
		}
	}
	if strings.Contains(page, "read after the next backup") {
		t.Error("the one-device sentence of a plain no-backup device is back on the card: the group says it once")
	}
}

// Why (#1117): the four tiles are filters that work without scripts (a link with a query and the card's anchor). Each
// tile's number must be exactly the devices its filter lists, and the three that hold a password's origin or its
// absence must add up to "On this broker", or a device is counted twice or lost between the tiles.
func TestPasswordCardTilesAreLinksWhoseCountsAreTheirGroups(t *testing.T) {
	e, _ := pwGroupsEnv(t, pwSeededFleet())
	_, page := e.do(t, "GET", "/settings/system?tab=mqtt", "admin", nil)
	sums := sumsOf(page)
	for label, want := range map[string]string{"On this broker": "10", "From backups": "1", "Entered by you": "4", "Password missing": "5"} {
		if sums[label] != want {
			t.Errorf("%s = %q, want %q (sums %v)", label, sums[label], want, sums)
		}
	}
	atoi := func(s string) int { n, _ := strconv.Atoi(s); return n }
	if atoi(sums["From backups"])+atoi(sums["Entered by you"])+atoi(sums["Password missing"]) != atoi(sums["On this broker"]) {
		t.Errorf("the tiles do not add up: %v", sums)
	}
	for _, link := range []string{
		`href="/tf/settings/system?tab=mqtt#card-devicepasswords"`,
		`href="/tf/settings/system?tab=mqtt&amp;pw=backups#card-devicepasswords"`,
		`href="/tf/settings/system?tab=mqtt&amp;pw=entered#card-devicepasswords"`,
		`href="/tf/settings/system?tab=mqtt&amp;pw=missing#card-devicepasswords"`,
	} {
		if !strings.Contains(page, link) {
			t.Errorf("no tile links to %s", link)
		}
	}
	if n := strings.Count(page, `aria-current="true"`); n < 1 || !strings.Contains(page, `aria-current="true"><div class="sys-sum-label">On this broker`) {
		t.Errorf("the default view does not mark its tile (aria-current count %d)", n)
	}

	count := func(filter string) (devices int, keys []string) {
		_, p := e.do(t, "GET", "/settings/system?tab=mqtt&pw="+filter, "admin", nil)
		for _, g := range pwGroupsOf(t, p) {
			devices += strings.Count(g.Block, `class="sys-store-name"`)
			keys = append(keys, g.Key)
		}
		return devices, keys
	}
	for filter, want := range map[string]struct {
		n    int
		keys string
	}{
		"":        {10, "mqttonly dmponly refused unusable nobackup pending nottested works"},
		"all":     {10, "mqttonly dmponly refused unusable nobackup pending nottested works"},
		"missing": {5, "mqttonly dmponly nobackup pending"},
		"backups": {1, "works"},
		"entered": {4, "refused unusable nottested works"},
	} {
		n, keys := count(filter)
		if n != want.n || strings.Join(keys, " ") != want.keys {
			t.Errorf("pw=%q lists %d devices in %v, want %d in %s", filter, n, keys, want.n, want.keys)
		}
	}
	// the filter is a closed list of words: anything else is the default view and is never written into the page
	_, odd := e.do(t, "GET", "/settings/system?tab=mqtt&pw=%3Cscript%3Ealert(1)%3C/script%3E", "admin", nil)
	if n, _ := count("zzz"); n != 10 || strings.Contains(odd, "<script>alert(1)") || strings.Contains(odd, "alert(1)") {
		t.Errorf("an unknown filter must show the default view and not be echoed (%d devices)", n)
	}
}

// Why (#1117): with taking passwords from backups switched off every device without a password needs an action, so a
// plain list of open rows would bring the long page back. An action group longer than the fold limit starts as an
// open fold (the rule of the Topic check); a short one stays open rows.
func TestPasswordCardLongActionGroupStartsAsAnOpenFold(t *testing.T) {
	var devs []pwDev
	for i := 0; i < foldOpen+1; i++ {
		devs = append(devs, pwDev{dev: model.Device{Name: fmt.Sprintf("dmp-%d", i)}, gap: GapDmpOnly, httpOK: true})
	}
	devs = append(devs, pwDev{dev: model.Device{Name: "nb"}, gap: GapNoBackup, httpOK: true})
	e, _ := pwGroupsEnv(t, devs)
	_, page := e.do(t, "GET", "/settings/system?tab=mqtt", "admin", nil)
	g := pwGroupByKey(pwGroupsOf(t, page), "dmponly")
	if g == nil || g.Tag != "details" || !g.Open || strings.Count(g.Block, ">Enter password<") != foldOpen+1 {
		t.Fatalf("a group of %d devices that need an action must be an open fold with its rows: %+v", foldOpen+1, g)
	}
	if nb := pwGroupByKey(pwGroupsOf(t, page), "nobackup"); nb == nil || nb.Open {
		t.Errorf("a group that resolves by itself stays closed: %+v", nb)
	}
}

// Why (#1117): a refusal must say why it refused and lead back to where the cause is fixed. "Nothing changed" with a
// button to the dashboard told neither. The missing broker password is refused on the confirmation page and on the
// post; both name the cause and carry exactly one button, back to the broker card. An unreadable inventory is not the
// same cause and must not claim a missing password.
func TestBrokerPasswordRefusalNamesTheCauseAndLeadsBackToTheBroker(t *testing.T) {
	e, _, svc := pwEnvSvc(t, &fakePWTester{}, &fakePWFleet{})
	if _, err := svc.Apply(context.Background(), sysconfig.Request{Actor: "t", Clear: []string{"MQTT_PASSWORD"}}); err != nil {
		t.Fatal(err)
	}
	h1 := regexp.MustCompile(`<h1[^>]*>([^<]*)</h1>`)
	check := func(name string, res *result, page string) {
		t.Helper()
		if res.StatusCode != 422 {
			t.Fatalf("%s: status %d", name, res.StatusCode)
		}
		if m := h1.FindStringSubmatch(page); m == nil || m[1] != "No broker password set" {
			t.Errorf("%s: title %v, want \"No broker password set\"", name, m)
		}
		card := page[strings.Index(page, "confirm-card"):]
		card = card[:strings.Index(card, "</section>")]
		if n := len(regexp.MustCompile(`class="btn[ "]`).FindAllString(card, -1)); n != 1 {
			t.Errorf("%s: %d buttons in the card, want 1:\n%s", name, n, card)
		}
		if !strings.Contains(card, ">Back to MQTT settings<") || !strings.Contains(card, `href="/tf/settings/system?tab=mqtt#card-broker"`) {
			t.Errorf("%s: the one button must lead back to the broker card:\n%s", name, card)
		}
		if strings.Contains(page, "Go to the dashboard") || strings.Contains(page, "Nothing changed") {
			t.Errorf("%s: the page still says it changed nothing or leads to the dashboard", name)
		}
	}
	res, page := e.do(t, "GET", "/settings/system/mqtt-passwords/broker", "admin", nil)
	check("confirmation page", res, page)
	res, page = e.do(t, "POST", "/settings/system/mqtt-passwords/broker", "admin", url.Values{"csrf": {"tok"}, "confirm": {"1"}, "id": {"12"}})
	check("post", res, page)

	// the other refusals keep their wording but also lead back with one button
	e2, _, _ := pwEnvSvc(t, &fakePWTester{}, &fakePWFleet{})
	res, page = e2.do(t, "POST", "/settings/system/mqtt-passwords/broker", "admin", url.Values{"csrf": {"tok"}, "id": {"12"}})
	if res.StatusCode != 422 || strings.Contains(page, "Go to the dashboard") || !strings.Contains(page, ">Back to the MQTT settings<") {
		t.Errorf("unconfirmed post: status %d, dashboard button or no way back", res.StatusCode)
	}

	// an inventory whose facts cannot be read is no missing password
	eErr := setupWith(t, func(d *Deps) {
		d.Transport = fakeFacts{err: errors.New("facts down")}
		d.PasswordFleet = &fakePWFleet{}
		d.SysConfig = svc
	})
	res, page = eErr.do(t, "GET", "/settings/system/mqtt-passwords/broker", "admin", nil)
	if strings.Contains(page, "No broker password set") {
		t.Errorf("an unreadable fleet was reported as a missing broker password (status %d)", res.StatusCode)
	}
}

// Why (#1117): moving the one-device sentences into the reason table must not change what the device page says. The
// words are what people have read since #609; the group sentences are new and live next to them.
func TestDevicePageSentencesStayAsTheyWere(t *testing.T) {
	failing := mqttFacts(pwNow, model.MQTTPasswordNone)
	working := failing
	working.HTTP = transport.HTTPState{State: transport.HTTPOK}
	if got, want := gapText(GapNoBackup, failing), "TasmoFleet reaches it only over MQTT, so no backup can bring its password: enter it, or use the broker password."; got != want {
		t.Errorf("MQTT only: %q", got)
	}
	if got, want := gapText(GapNoBackup, working), "No backup yet, so there is no password to take. It is read after the next backup."; got != want {
		t.Errorf("no backup: %q", got)
	}
}
