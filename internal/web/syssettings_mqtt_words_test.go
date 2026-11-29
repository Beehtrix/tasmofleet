package web

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/hellwand/tasmofleet/internal/config"
	"github.com/hellwand/tasmofleet/internal/discovery"
	"github.com/hellwand/tasmofleet/internal/model"
	"github.com/hellwand/tasmofleet/internal/sysconfig"
)

// resultLines are the texts of every test result line of a page or a swapped row, in order, with the tone class.
var resultLine = regexp.MustCompile(`<(?:span|div) class="sys-test-res (t-[a-z]+)" role="([a-z]+)">([^<]*)</(?:span|div)>`)

func resultLines(body string) [][]string { return resultLine.FindAllStringSubmatch(body, -1) }

// Why (#1115, A6-019): a test result read "MQTT connection test: failed: this address is not allowed as a broker":
// the test's name, then the word "failed" as a second prefix, in red, and nothing about what to do. A person reads
// "Could not connect: <reason>." for a refusal and "Connected to <broker> as <user>" for a success, and the page
// (full or the row a script swaps in) says it the same way in Settings and in the setup. The word "failed" is
// sysconfig's contract with the page and must never be shown: it only picks the tone.
func TestConnectionTestResultsReadInPlainWords(t *testing.T) {
	refusedMQTT := func(context.Context, sysconfig.MQTTParams) error {
		return errors.New("no MQTT broker reachable at broker.lan:1883")
	}
	refusedSSO := func(context.Context, string) (string, error) {
		return "", errors.New("no usable OIDC provider at idp.example")
	}
	// the reasons themselves may hold the words the contract is made of; only the prefix counts
	tricky := func(context.Context, sysconfig.MQTTParams) error {
		return errors.New("connected nowhere, dial failed: refused")
	}

	type tc struct {
		name, path string
		form       url.Values
		mqtt       func(context.Context, sysconfig.MQTTParams) error
		sso        func(context.Context, string) (string, error)
		htmx       bool
		tone, role string
		text       string
	}
	broker := url.Values{"csrf": {"tok"}, "v.MQTT_URL": {"tcp://broker.lan:1883"}}
	withUser := url.Values{"csrf": {"tok"}, "v.MQTT_URL": {"tcp://broker.lan:1883"}, "v.MQTT_USER": {"tasmofleet"}}
	userCalledFailed := url.Values{"csrf": {"tok"}, "v.MQTT_URL": {"tcp://broker.lan:1883"}, "v.MQTT_USER": {"failed"}}
	idp := url.Values{"csrf": {"tok"}, "v.OIDC_ISSUER": {"https://idp.example/"}}
	for _, htmx := range []bool{false, true} {
		for _, c := range []tc{
			{name: "MQTT refused", path: "/settings/system/mqtt-test", form: broker, mqtt: refusedMQTT, tone: "t-danger", role: "alert", text: "Could not connect: no MQTT broker reachable at broker.lan:1883."},
			{name: "MQTT refusal whose reason holds the contract words", path: "/settings/system/mqtt-test", form: broker, mqtt: tricky, tone: "t-danger", role: "alert", text: "Could not connect: connected nowhere, dial failed: refused."},
			{name: "MQTT connected", path: "/settings/system/mqtt-test", form: broker, tone: "t-ok", role: "status", text: "Connected to tcp://broker.lan:1883"},
			{name: "MQTT connected with a user", path: "/settings/system/mqtt-test", form: withUser, tone: "t-ok", role: "status", text: "Connected to tcp://broker.lan:1883 as tasmofleet"},
			{name: "a user called failed is still a success", path: "/settings/system/mqtt-test", form: userCalledFailed, tone: "t-ok", role: "status", text: "Connected to tcp://broker.lan:1883 as failed"},
			{name: "SSO refused", path: "/settings/system/sso-test", form: idp, sso: refusedSSO, tone: "t-danger", role: "alert", text: "Could not reach the sign-in provider: no usable OIDC provider at idp.example."},
			{name: "SSO answered", path: "/settings/system/sso-test", form: idp, tone: "t-ok", role: "status", text: "Discovery OK"},
		} {
			c.htmx = htmx
			name := c.name
			if htmx {
				name += " (swapped row)"
			}
			t.Run(name, func(t *testing.T) {
				// one environment per test: the service rate-limits tests to one per few seconds
				e, _, _, _ := sysEnvTesters(t, true, c.mqtt, c.sso, nil)
				hdr := []string{}
				if c.htmx {
					hdr = []string{"HX-Request", "true"}
				}
				r, body := e.do(t, "POST", c.path, "admin", c.form, hdr...)
				if r.StatusCode != 200 {
					t.Fatalf("status %d: %s", r.StatusCode, body)
				}
				lines := resultLines(body)
				if len(lines) != 1 {
					t.Fatalf("want one result line, got %d: %s", len(lines), body)
				}
				if got := lines[0]; got[1] != c.tone || got[2] != c.role || got[3] != c.text {
					t.Errorf("result line = tone %s role %s %q, want tone %s role %s %q", got[1], got[2], got[3], c.tone, c.role, c.text)
				}
			})
		}
	}
}

// Why (#1115): the setup page has its own copy of the result line; it must read like the Settings one, or the same
// test says two things. A refusal on the setup is "Could not connect: ...", a success "Connected to ...".
func TestSetupConnectionTestReadsLikeSettings(t *testing.T) {
	for _, c := range []struct {
		name, text string
		tester     func(context.Context, sysconfig.MQTTParams) error
		tone       string
	}{
		{"connected", "Connected to tcp://broker.lan:1883", nil, "t-ok"},
		{"refused", "Could not connect: the broker answered but refused the credentials.", func(context.Context, sysconfig.MQTTParams) error {
			return errors.New("the broker answered but refused the credentials")
		}, "t-danger"},
	} {
		t.Run(c.name, func(t *testing.T) {
			fs := &fakeSetup{}
			e, svc, _, _ := sysEnvTesters(t, true, c.tester, nil, func(d *Deps) { d.Setup = fs })
			fs.svc = svc
			r, body := e.do(t, "POST", "/setup/mqtt-test", "admin", url.Values{"csrf": {"tok"}, "v.DEVICE_NETWORKS": {"192.168.7.0/24"}, "mqtt.host": {"broker.lan"}, "mqtt.port": {"1883"}})
			if r.StatusCode != 200 {
				t.Fatalf("status %d", r.StatusCode)
			}
			lines := resultLines(body)
			if len(lines) != 1 || lines[0][1] != c.tone || lines[0][3] != c.text {
				t.Errorf("result lines = %v, want one %s %q", lines, c.tone, c.text)
			}
		})
	}
}

// Why (#1115, A6-026): the webhook format's help was a 120-word popover on an info icon (not reachable by hover on
// a touch screen). Each format now shows one line under the select with an address to start from, and the form
// shows only the line of the chosen format: the page without scripts draws it from the stored value, and sysform.js
// switches it with the select through the same data-depends rule every other dependent uses. The loop is over the
// formats the server accepts, so a format added without a line fails here instead of showing nothing.
func TestWebhookCardShowsOneExampleLinePerFormat(t *testing.T) {
	e, svc := notifyEnv(t, &fakeNotify{})
	if _, err := svc.Apply(t.Context(), sysconfig.Request{Actor: "admin", Values: map[string]string{"NOTIFY_WEBHOOK": "true", "NOTIFY_WEBHOOK_URL": "http://hass.lan/x", "NOTIFY_WEBHOOK_FORMAT": config.NotifyFormatNtfy}}); err != nil {
		t.Fatal(err)
	}
	_, body := e.do(t, "GET", "/settings/system?tab=notifications", "admin", nil)
	card := between(body, `id="card-notify-webhook"`, "</section>")
	line := regexp.MustCompile(`<[a-z]+ ([^>]*data-example="([a-z]+)"[^>]*)>([^<]+)<`)
	found := map[string][]string{}
	for _, m := range line.FindAllStringSubmatch(card, -1) {
		found[m[2]] = m
	}
	for _, f := range config.NotifyChoices("NOTIFY_WEBHOOK_FORMAT") {
		m, ok := found[f]
		if !ok {
			t.Errorf("format %q has no example line under the select", f)
			continue
		}
		if strings.TrimSpace(m[3]) == "" {
			t.Errorf("format %q: the example line is empty", f)
		}
		if !strings.Contains(m[1], `data-depends="v.NOTIFY_WEBHOOK_FORMAT=`+f+`"`) {
			t.Errorf("format %q: the line does not follow the select by the data-depends rule: %s", f, m[1])
		}
		stored := f == config.NotifyFormatNtfy
		if off := strings.Contains(m[1], "is-off"); off == stored {
			t.Errorf("format %q (stored: %v): is-off = %v, only the stored format's line may show without scripts", f, stored, off)
		}
		if !strings.Contains(m[1], "dep-hide") {
			t.Errorf("format %q: an off line must be hidden, not faded (dep-hide): %s", f, m[1])
		}
	}
	if len(found) != len(config.NotifyChoices("NOTIFY_WEBHOOK_FORMAT")) {
		t.Errorf("%d example lines for %d formats", len(found), len(config.NotifyChoices("NOTIFY_WEBHOOK_FORMAT")))
	}
	if strings.Contains(card, "trigger.json.event") || strings.Contains(card, "Details under the info icon") {
		t.Error("the long format help is still on the card")
	}
	// the line is also a state of the page for an environment-fixed format: the stored value counts
	if !strings.Contains(card, "ntfy.sh") {
		t.Errorf("the ntfy line should show an ntfy address: %s", card)
	}
}

// Why (#1115, A6-020): the same setting looked different in the wizard and in Settings (label "MQTT broker host" and
// "Host", a TLS checkbox and a TLS switch, two sentences for what an empty host does). One group draws both, so the
// two cannot drift: the same label, the same placeholder, TLS as a switch.
func TestWizardAndSettingsDrawTheBrokerFieldsTheSameWay(t *testing.T) {
	fs := &fakeSetup{}
	e, svc, _, _ := sysEnvWithDeps(t, func(d *Deps) { d.Setup = fs })
	fs.svc = svc
	if _, err := svc.Apply(t.Context(), sysconfig.Request{Actor: "t", Clear: []string{"DEVICE_NETWORKS"}}); err != nil {
		t.Fatal(err)
	}
	_, wizard := e.do(t, "GET", "/setup", "admin", nil)
	_, settings := e.do(t, "GET", "/settings/system?tab=mqtt", "admin", nil)
	for name, page := range map[string]string{"wizard": wizard, "settings": settings} {
		group := page // the broker is drawn once per page, so the page is the group
		if !strings.Contains(group, ">Broker host<") {
			t.Errorf("%s: the host is not labelled Broker host: %s", name, group)
		}
		if !strings.Contains(group, `placeholder="Leave empty to poll devices over HTTP"`) {
			t.Errorf("%s: the placeholder does not say what an empty host does: %s", name, group)
		}
		if !regexp.MustCompile(`<input type="checkbox" role="switch"[^>]*name="mqtt\.tls"`).MatchString(group) {
			t.Errorf("%s: TLS is not a switch: %s", name, group)
		}
		if !strings.Contains(group, ">Use TLS<") {
			t.Errorf("%s: TLS is not called Use TLS", name)
		}
		for _, old := range []string{"MQTT broker host", "empty: MQTT off", "empty: poll over HTTP only"} {
			if strings.Contains(page, old) {
				t.Errorf("%s: the old wording %q is still on the page", name, old)
			}
		}
	}
}

// Why (#1115, A6-019): "Test discovery" (a button) and "SSO check" (its result) were two names for one test, and
// neither said what is tested ("Test discovery" is also the name of a tab). The button is "Test sign-in provider", it
// is the only name, and it follows the issuer field: with the field empty there is nothing to test, so the button is
// off instead of the result calling it a failure (sysform.js reads the rule; the e2e spec drives it).
func TestSignInTestIsNamedOnceAndFollowsTheIssuer(t *testing.T) {
	e, _, _, _ := sysEnv(t, true)
	_, page := e.do(t, "GET", "/settings/system?tab=signin", "admin", nil)
	row := regexp.MustCompile(`<div class="sys-test"[^>]*>\s*<button[^>]*sso-test[^<]*<`).FindString(page)
	if !strings.Contains(row, ">Test sign-in provider<") || !strings.Contains(row, `data-depends="v.OIDC_ISSUER!="`) {
		t.Errorf("the sign-in test row is not named once and bound to the issuer field: %s", row)
	}
	for _, old := range []string{"Test discovery", "SSO check"} {
		if strings.Contains(page, old) {
			t.Errorf("%q is still a name of the test", old)
		}
	}
	_, swapped := e.do(t, "POST", "/settings/system/sso-test", "admin", url.Values{"csrf": {"tok"}, "v.OIDC_ISSUER": {"https://idp.example/"}}, "HX-Request", "true")
	if !strings.Contains(swapped, ">Test sign-in provider<") || !strings.Contains(swapped, `data-depends="v.OIDC_ISSUER!="`) {
		t.Errorf("the row a test swaps in lost its name or its rule: %s", swapped)
	}
}

// Why (#1115, A6-041): the Topics card held one field called "Full topic pattern" with an info text about discovery
// ("Discovery listens on tasmota/discovery/+/config"), which is a different setting. The field is "Topic pattern" and
// the discovery note, which is about what the pattern leaves alone, is its help.
func TestTopicPatternCarriesTheDiscoveryNoteAsHelp(t *testing.T) {
	e, _, _, _ := sysEnv(t, true)
	_, page := e.do(t, "GET", "/settings/system?tab=mqtt", "admin", nil)
	card := between(page, `id="card-topics"`, "</section>")
	if !strings.Contains(card, ">Topic pattern<") || strings.Contains(card, "Full topic pattern") {
		t.Errorf("the field is not called Topic pattern: %s", card)
	}
	if !strings.Contains(card, "%prefix%") || !strings.Contains(strings.ToLower(card), "discovery") {
		t.Errorf("the help lost the rule or the discovery note: %s", card)
	}
	if strings.Contains(card, `id="info-MQTT_FULLTOPIC"`) {
		t.Error("the note about discovery still sits behind an info icon")
	}
	if f, _ := sysconfig.Lookup("MQTT_FULLTOPIC"); f.Label != "Topic pattern" {
		t.Errorf("the audit log and About call it %q, the page Topic pattern: one name per setting (#1114)", f.Label)
	}
}

// discoveryEnv is an admin environment whose discovery lists n new devices.
func discoveryEnv(t *testing.T, n int, mqtt string) *env {
	t.Helper()
	fd := &fakeDiscovery{}
	for i := 0; i < n; i++ {
		fd.props = append(fd.props, discovery.Proposal{ID: int64(i + 1), Version: "v", Kind: discovery.KindNew, Via: "mqtt", SeenAt: time.Now(),
			Device: model.Device{Name: "plug", Address: "10.0.0." + string(rune('1'+i)), MAC: "aa:bb:cc:dd:ee:0" + string(rune('1'+i))}})
	}
	e, _, _, _ := sysEnvWithDeps(t, func(d *Deps) { d.Discovery = fd; d.MQTT = func() string { return mqtt } })
	return e
}

// Why (#1115, A6-028): the discovery card said "Open Discovered" for a page the navigation calls Add devices, and
// printed a topic wildcard ("tasmota/discovery/+/config") that means nothing to the person. The button names the page
// the navigation names, with the number of devices that wait when there are some.
func TestDiscoveryCardUsesTheNamesOfTheNavigation(t *testing.T) {
	for _, c := range []struct {
		n    int
		want string
	}{{3, "Review 3 new devices"}, {1, "Review 1 new device"}, {0, "Go to Add devices"}} {
		e := discoveryEnv(t, c.n, "connected")
		_, page := e.do(t, "GET", "/settings/system?tab=network", "admin", nil)
		card := between(page, `id="card-mqttdiscovery"`, "</section>")
		if !strings.Contains(card, ">"+c.want+"<") {
			t.Errorf("%d waiting: the button does not read %q: %s", c.n, c.want, card)
		}
		for _, bad := range []string{"Open Discovered", "+/config", "tasmota/discovery", "Discovered page"} {
			if strings.Contains(card, bad) {
				t.Errorf("%d waiting: %q is still on the discovery card", c.n, bad)
			}
		}
	}
	// every state of the status line, not only the listening one
	for _, mqtt := range []string{"connected", "disconnected", "disabled"} {
		e := discoveryEnv(t, 0, mqtt)
		_, page := e.do(t, "GET", "/settings/system?tab=network", "admin", nil)
		if strings.Contains(between(page, `id="card-mqttdiscovery"`, "</section>"), "+/config") {
			t.Errorf("MQTT %s: the status prints a topic wildcard", mqtt)
		}
	}
	e, _, _, _ := sysEnvWithDeps(t, func(d *Deps) { d.MQTT = func() string { return "connected" } })
	e.do(t, "POST", "/settings/system", "admin", url.Values{"csrf": {"tok"}, "b.DISCOVERY_MQTT": {"1"}, "v.DISCOVERY_MQTT": {"false"}})
	_, off := e.do(t, "GET", "/settings/system?tab=network", "admin", nil)
	if strings.Contains(between(off, `id="card-mqttdiscovery"`, "</section>"), "+/config") {
		t.Error("discovery off: the status prints a topic wildcard")
	}
}

// Why (#1115, A6-029): with the scheduled scan off, its interval and its 85 px empty textarea stayed on the page,
// faded. The fields are hidden while the switch is off (the same data-depends rule hides them live), and "device
// networks" is named once, as the link. A refused value in a hidden field must still be seen: a message that sits in
// a hidden field is a save that fails for no visible reason.
func TestScanFieldsAreHiddenWhileTheScanIsOff(t *testing.T) {
	e, svc, _, _ := sysEnv(t, true)
	scan := func() string {
		_, page := e.do(t, "GET", "/settings/system?tab=network", "admin", nil)
		return between(page, `id="card-scan"`, "</section>")
	}
	off := scan()
	group := regexp.MustCompile(`<div class="dep[^"]*"[^>]*data-depends="v.DISCOVERY_SCAN"[^>]*>`).FindString(off)
	if !strings.Contains(group, "dep-hide") || !strings.Contains(group, "is-off") || !strings.Contains(group, "inert") {
		t.Errorf("scan off: the fields are not hidden by the page itself: %q", group)
	}
	if n := strings.Count(plain(off), "device networks"); n != 1 {
		t.Errorf("the card says \"device networks\" %d times, want once (the link): %s", n, plain(off))
	}
	if _, err := svc.Apply(t.Context(), sysconfig.Request{Actor: "admin", Values: map[string]string{"DISCOVERY_SCAN": "true", "DISCOVERY_SCAN_CIDRS": "172.31.13.0/24"}}); err != nil {
		t.Fatal(err)
	}
	on := regexp.MustCompile(`<div class="dep[^"]*"[^>]*data-depends="v.DISCOVERY_SCAN"[^>]*>`).FindString(scan())
	if on == "" || strings.Contains(on, "is-off") || strings.Contains(on, "inert") {
		t.Errorf("scan on: the fields must be live: %q", on)
	}
	// a refused value keeps its group on screen
	if _, err := svc.Apply(t.Context(), sysconfig.Request{Actor: "admin", Values: map[string]string{"DISCOVERY_SCAN": "false"}}); err != nil {
		t.Fatal(err)
	}
	r, body := e.do(t, "POST", "/settings/system?tab=network", "admin", url.Values{"csrf": {"tok"}, "v.DISCOVERY_SCAN": {"false"}, "b.DISCOVERY_SCAN": {"1"}, "v.DISCOVERY_SCAN_CIDRS": {"not-a-network"}})
	if r.StatusCode != 422 {
		t.Fatalf("a bad network was not refused: %d", r.StatusCode)
	}
	refused := between(body, `id="card-scan"`, "</section>")
	if g := regexp.MustCompile(`<div class="dep[^"]*"[^>]*data-depends="v.DISCOVERY_SCAN"[^>]*>`).FindString(refused); strings.Contains(g, "dep-hide") {
		t.Errorf("the group holds a refused value and is hidden: %q", g)
	}
	if !strings.Contains(refused, `class="ufield-err"`) {
		t.Errorf("the refusal is not shown: %s", refused)
	}
}

// Why (#1115, A6-024, A6-027): the Browser and Web Push cards both said "Blocked by this browser" for the same
// permission, and the channel cards named the same action in three ways ("Send test", "Send e-mail", "From").
func TestNotificationCardsSpeakOneLanguage(t *testing.T) {
	e, svc := notifyEnv(t, &fakeNotify{})
	if _, err := svc.Apply(t.Context(), sysconfig.Request{Actor: "admin", Values: map[string]string{"NOTIFY_WEBHOOK": "true", "NOTIFY_WEBHOOK_URL": "http://hass.lan/x", "NOTIFY_SMTP": "true", "NOTIFY_SMTP_HOST": "mail.lan", "NOTIFY_SMTP_FROM": "tasmofleet@example.com", "NOTIFY_SMTP_TO": "me@example.com"}}); err != nil {
		t.Fatal(err)
	}
	_, page := e.do(t, "GET", "/settings/system?tab=notifications", "admin", nil)
	text := plain(page)
	for _, want := range []string{"Send a test", "Send by e-mail", ">Sender<", ">Send to<"} {
		if !strings.Contains(page, want) && !strings.Contains(text, want) {
			t.Errorf("the notifications tab lacks %q", want)
		}
	}
	for _, bad := range []string{">Send test<", "Send e-mail", ">From<", ">To<", "No provider APIs"} {
		if strings.Contains(page, bad) || strings.Contains(text, bad) {
			t.Errorf("the notifications tab still says %q", bad)
		}
	}
}
