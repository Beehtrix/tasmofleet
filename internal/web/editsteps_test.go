package web

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/hellwand/tasmofleet/internal/importer"
	"github.com/hellwand/tasmofleet/internal/inventory"
)

var optionRe = regexp.MustCompile(`<option value="([^"]*)"[^>]*>([^<]*)</option>`)

// Why (#1122, A2-037): the Delete link sat inside the form footer next to Cancel and Save, one mis-aimed click from
// Cancel. The delete dialog of #1123 is drawn outside the form, with its opener set apart from the two buttons that
// belong to the form; without JavaScript the opener still leads to the delete page. The dialog names the stored
// name, not the one typed into a refused form.
func TestEditPageDeleteIsOutsideTheFormAndAsksInTheDialog(t *testing.T) {
	e := setup(t)
	check := func(name, body string) {
		t.Helper()
		form := sliceFrom(t, body, `<form class="devform`, `</form>`)
		if strings.Contains(form, "Delete") || strings.Contains(form, "/delete") {
			t.Errorf("%s: Delete is still inside the edit form:\n%s", name, form)
		}
		if n := strings.Count(body, `<dialog id="dlg-device-delete"`); n != 1 {
			t.Fatalf("%s: %d delete dialogs, want one", name, n)
		}
		end := strings.Index(body, `</form>`)
		if dlg := strings.Index(body, `<dialog id="dlg-device-delete"`); dlg < end {
			t.Errorf("%s: the dialog is inside the form (a form cannot nest)", name)
		}
		tail := body[end:]
		opener := regexp.MustCompile(`<a [^>]*href="/tf/devices/1/delete"[^>]*>`).FindString(tail)
		if opener == "" || !strings.Contains(opener, deviceDeleteDialogID) {
			t.Errorf("%s: no opener of the dialog with the delete page as its address: %q", name, opener)
		}
		if !strings.Contains(tail, "Delete device") || strings.Contains(tail, "Delete device…") {
			t.Errorf("%s: the opener says Delete device, without dots (the dialog is the confirmation)", name)
		}
	}
	_, body := e.do(t, "GET", "/devices/1/edit", "admin", nil)
	check("get", body)
	_, refused := e.do(t, "POST", "/devices/1", "admin", url.Values{"csrf": {"tok"}, "name": {"typed-new-name"}, "address": {"10.0.0.1"}, "port": {"x"}})
	check("refused", refused)
	dlg := sliceFrom(t, refused, `<dialog id="dlg-device-delete"`, `</dialog>`)
	if !strings.Contains(dlg, "Delete kitchen?") || strings.Contains(dlg, "typed-new-name") {
		t.Errorf("the dialog must name the stored device:\n%s", dlg)
	}
}

// Why (#1122, A2-037): the select named a source, one of its options a command and its help two Tasmota commands.
// Only the labels change; the stored values stay, because they are what the form posts and what the learner stores.
// A swap of two labels would make a person send the broker password to a device's topic, so the value-to-label
// pairs are pinned, not just their order.
func TestEditMQTTPasswordWordsChangedButNotItsStoredValues(t *testing.T) {
	e, _ := mqttEnv(t, ownDevice())
	_, body := e.do(t, "GET", "/devices/7/edit", "admin", nil)
	sel := sliceFrom(t, body, `name="mqtt_password_mode"`, `</select>`)
	var got [][2]string
	for _, m := range optionRe.FindAllStringSubmatch(sel, -1) {
		got = append(got, [2]string{m[1], m[2]})
	}
	want := [][2]string{{"", "Not set"}, {"broker", "TasmoFleet default"}, {"own", "This device’s own"}, {"empty", "No password"}}
	if len(got) != len(want) {
		t.Fatalf("options %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("option %d is %v, want %v", i, got[i], want[i])
		}
	}
	text := visibleText(body)
	for _, want := range []string{"MQTT password", "Own MQTT password", "File access", "Skip in firmware updates"} {
		if !strings.Contains(text, want) {
			t.Errorf("the form lacks %q", want)
		}
	}
	for _, gone := range []string{"MQTT password source", "FileDownload", "FileUpload", "Exclude from OTA", "“Own password”", `"Own password"`} {
		if strings.Contains(text, gone) || strings.Contains(body, gone) {
			t.Errorf("the old wording %q is back", gone)
		}
	}
}

// Why (#1130): a refused post with an invalid port redrew the form with the web user, tags, notes and the firmware
// box of the stored device, because applyForm returned at the port before reading them: the person's typing was
// gone. Everything else is read first and the port is reported last. A typed web password is never echoed; the
// "stored password" statements follow the stored record, not the post; and a "remove" tick comes back only when
// no new password was typed (a typed password wins over the tick, and it is gone from the page, so a tick drawn for
// a post that carried both would delete the stored password on the next save).
func TestRefusedEditKeepsWhatWasTypedAndNeverEchoesAPassword(t *testing.T) {
	e := setup(t)
	post := func(id string, extra url.Values) string {
		t.Helper()
		f := url.Values{"csrf": {"tok"}, "name": {"typed-name"}, "address": {"10.0.0.1"}, "port": {"abc"}, "http_user": {"bob"},
			"tags": {"one, two"}, "notes": {"typed notes"}, "ota_excluded": {"1"}}
		for k, v := range extra {
			f[k] = v
		}
		res, body := e.do(t, "POST", "/devices/"+id, "admin", f)
		if res.StatusCode != 422 {
			t.Fatalf("status %d", res.StatusCode)
		}
		return body
	}
	body := post("1", nil)
	for _, want := range []string{`value="typed-name"`, `value="bob"`, `value="one, two"`, `>typed notes</textarea>`} {
		if !strings.Contains(body, want) {
			t.Errorf("a refused post lost %q", want)
		}
	}
	if !regexp.MustCompile(`name="ota_excluded"[^>]*checked`).MatchString(body) && !regexp.MustCompile(`checked[^>]*name="ota_excluded"`).MatchString(body) {
		t.Error("a refused post lost the firmware box")
	}
	if !strings.Contains(body, `name="clear_password"`) || strings.Contains(body, `name="clear_password" value="1" checked`) {
		t.Error("the stored password is offered for removal, unticked unless it was ticked")
	}
	ticked := post("1", url.Values{"clear_password": {"1"}})
	if !regexp.MustCompile(`name="clear_password"[^>]*checked|checked[^>]*name="clear_password"`).MatchString(ticked) {
		t.Errorf("a ticked Remove must come back ticked:\n%s", ticked)
	}
	both := post("1", url.Values{"clear_password": {"1"}, "http_password": {"typed-secret-4711"}})
	if strings.Contains(both, "typed-secret-4711") {
		t.Error("a typed web password is echoed")
	}
	if regexp.MustCompile(`name="clear_password"[^>]*checked|checked[^>]*name="clear_password"`).MatchString(both) {
		t.Error("a typed password wins over Remove; the tick must not come back, it would delete the stored password")
	}
	// device 2 has no stored password: a typed one must not make the page claim that one is stored
	typed := post("2", url.Values{"http_password": {"typed-secret-4711"}, "address": {"10.0.0.2"}})
	if strings.Contains(typed, "typed-secret-4711") || strings.Contains(typed, "stored web password will be sent") || strings.Contains(typed, `name="clear_password"`) {
		t.Errorf("the page claims a stored password for a device without one:\n%s", typed)
	}
}

// Why (#1130): the same refusal on Add by address. The fleet default password the form asks for is filled in
// before the refusal is known; only the blanking in renderAdd keeps it out of the page, so it is pinned.
func TestRefusedAddKeepsWhatWasTypedAndNeverEchoesAPassword(t *testing.T) {
	e := setupWith(t, func(d *Deps) { d.DefaultDevicePassword = func() string { return "fleet-fake-pw" } })
	res, body := e.do(t, "POST", "/devices/new", "admin", url.Values{"csrf": {"tok"}, "address": {"10.0.0.50"}, "port": {"abc"},
		"http_user": {"bob"}, "name": {"typed-name"}, "tags": {"one, two"}, "notes": {"typed notes"}, "use_default_password": {"1"}, "http_password": {"typed-secret-4711"}})
	if res.StatusCode != 422 {
		t.Fatalf("status %d", res.StatusCode)
	}
	for _, want := range []string{`value="bob"`, `value="typed-name"`, `value="one, two"`, `>typed notes</textarea>`} {
		if !strings.Contains(body, want) {
			t.Errorf("a refused add lost %q", want)
		}
	}
	for _, secret := range []string{"typed-secret-4711", "fleet-fake-pw"} {
		if strings.Contains(body, secret) {
			t.Errorf("the refused add page contains a password: %q", secret)
		}
	}
	_, body = e.do(t, "POST", "/devices/new", "admin", url.Values{"csrf": {"tok"}, "address": {"10.0.0.50"}, "port": {"abc"}, "use_default_password": {"1"}})
	if strings.Contains(body, "fleet-fake-pw") {
		t.Error("the fleet default password reaches the page of a refused add")
	}
}

// Why (#1130): one spelling for one thing. The address field, its error and the card note said "hostname", the other
// errors "DNS name"; the person reads the same word everywhere on the page.
func TestAddByAddressSpellsHostNameOnce(t *testing.T) {
	e := setup(t)
	_, page := e.do(t, "GET", "/devices/new", "admin", nil)
	seen := visibleText(page)
	if !strings.Contains(seen, "IP address or host name") || strings.Contains(seen, "hostname") || strings.Contains(seen, "DNS name") {
		t.Errorf("Add by address still mixes the spellings: %s", seen)
	}
	_, body := e.do(t, "POST", "/devices/new", "admin", url.Values{"csrf": {"tok"}, "address": {"attic heater"}})
	if txt := visibleText(body); !strings.Contains(txt, "Enter an IP address or host name without spaces") || strings.Contains(txt, "hostname") {
		t.Errorf("the address error: %s", txt)
	}
	for _, detail := range []string{"address is empty", "address has a path"} {
		if _, msg := formProblem(fmt.Errorf("%w: %s", inventory.ErrInvalid, detail)); strings.Contains(msg, "DNS name") {
			t.Errorf("formProblem says DNS name for %q: %s", detail, msg)
		}
	}
}

// Why (#1130): "did not answer yet" was said of every unprobed row, but that count also holds devices that answered
// with a password request or a refused API. They were not checked, which is all that is known.
func TestImportSummaryCountsUnprobedRowsAsNotCheckedYet(t *testing.T) {
	rep := reportView(importer.Report{Created: 1, Unprobed: 3})
	if want := "1 device added and 3 could not be checked yet."; rep.Summary != want {
		t.Errorf("summary %q, want %q", rep.Summary, want)
	}
}

// Why (#1130): the default device credentials' web user is fixed by Tasmota. A dashed box looks like an input that
// can be edited; the design system shows a fixed value as text.
func TestSystemSettingsShowsTheDefaultWebUserAsText(t *testing.T) {
	e, _, _, _ := sysEnvFull(t, true, nil)
	_, body := e.do(t, "GET", sysPath+"?tab=devices", "admin", nil)
	if strings.Contains(body, `in ro mono`) || strings.Contains(body, `class="in ro`) {
		t.Errorf("the dashed read-only box is back:\n%s", body)
	}
	if !strings.Contains(body, `<div class="sf-ro mono">admin</div>`) {
		t.Errorf("the web user is not shown as text")
	}
}

// Why: "Remove the stored web password" only works when the box posts what the server reads. It posted "on" while the
// server compares with "1", so the form said saved and the password stayed stored and kept being sent. The test posts
// what the rendered box posts, so losing its value again fails here and not in a person's browser.
func TestRemoveBoxPostsWhatTheServerReads(t *testing.T) {
	e := setup(t)
	_, body := e.do(t, "GET", "/devices/1/edit", "admin", nil)
	v := postedValue(body, "clear_password")
	if v == "" {
		t.Fatal("a device with a stored web password offers no remove box")
	}
	res, _ := e.do(t, "POST", "/devices/1", "admin", url.Values{"csrf": {"tok"}, "name": {"kitchen"}, "address": {"10.0.0.1"}, "clear_password": {v}})
	if res.StatusCode != 303 {
		t.Fatalf("status %d", res.StatusCode)
	}
	if got := e.inv.devs[1].HTTPPassword; got != "" {
		t.Fatalf("the box posted %q and the web password is still stored", v)
	}
}
