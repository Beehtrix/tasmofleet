package web

import (
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/hellwand/tasmofleet/internal/sysconfig"
)

// signinFold is the "Advanced mapping" fold of the sign-in tab: its opening tag and what it holds.
func signinFold(t *testing.T, tab string) (open bool, inner string) {
	t.Helper()
	i := strings.Index(tab, `<details class="fold"`)
	if i < 0 {
		t.Fatal("the sign-in tab has no fold")
	}
	rest := tab[i:]
	end := strings.Index(rest, "</details>")
	if end < 0 {
		t.Fatal("the fold is not closed")
	}
	rest = rest[:end]
	head := rest[:strings.Index(rest, ">")]
	if !strings.Contains(rest, "<summary>Advanced mapping") {
		t.Fatalf("the fold is not called Advanced mapping: %.200s", rest)
	}
	return strings.Contains(head, "open"), rest
}

// Why (#1116, A6-006): a home-lab user with an Authentik or Keycloak had to translate 11 fields of OIDC vocabulary and
// environment variable names. The tab speaks in the words the person knows (address, client, groups), says "identity
// provider" once, never prints a variable name (a locked field says "Set outside the app"), and keeps the four fields
// that are set once and almost never changed (scopes and the three claims) in a fold that is closed on a normal load.
func TestSignInTabSpeaksPlainWords(t *testing.T) {
	e, _, _, _ := sysEnvWith(t, true, "TASMOFLEET_OIDC_CLIENT_ID=envid", "TASMOFLEET_ADMIN_GROUPS=adm")
	_, page := e.do(t, "GET", "/settings/system?tab=signin", "admin", nil)
	tab := tabBody(t, page, "signin")
	if strings.Contains(tab, "TASMOFLEET_") {
		t.Errorf("the sign-in tab names an environment variable: %s", regexp.MustCompile(`.{60}TASMOFLEET_.{40}`).FindString(tab))
	}
	if strings.Contains(tab, "IdP") || strings.Contains(tab, "Admin groups") || strings.Contains(tab, "Operator groups") {
		t.Error("the tab keeps jargon: IdP, Issuer URL, Admin groups or Operator groups")
	}
	// the technical name sits next to the label as a mono secondary term, outside the label, and nowhere else
	if strings.Count(tab, `<span class="lbl-term mono">Issuer URL</span>`) != 1 || strings.Count(tab, "Issuer URL") != 1 {
		t.Error("the sign-in provider address lacks its one secondary term Issuer URL")
	}
	for _, want := range []string{">Sign-in provider address<", ">Client ID<", ">Client secret<", ">Groups that are admins<", ">Groups that are operators<", "Advanced mapping"} {
		if !strings.Contains(tab, want) {
			t.Errorf("the tab lacks %q", want)
		}
	}
	if n := strings.Count(strings.ToLower(tab), "identity provider"); n != 1 {
		t.Errorf("\"identity provider\" is spelled out %d times, want once", n)
	}

	open, fold := signinFold(t, tab)
	if open {
		t.Error("the fold is open on a normal load")
	}
	for _, k := range []string{"OIDC_SCOPES", "OIDC_NAME_CLAIM", "OIDC_GROUPS_CLAIM", "OIDC_USERNAME_CLAIM"} {
		if !strings.Contains(fold, `name="v.`+k+`"`) {
			t.Errorf("%s is not in the fold", k)
		}
	}
	outside := strings.Replace(tab, fold, "", 1)
	for _, k := range []string{"OIDC_SCOPES", "OIDC_NAME_CLAIM", "OIDC_GROUPS_CLAIM", "OIDC_USERNAME_CLAIM"} {
		if strings.Contains(outside, `name="v.`+k+`"`) {
			t.Errorf("%s is outside the fold too", k)
		}
	}
	for _, k := range []string{"OIDC_ISSUER", "OIDC_CLIENT_SECRET", "OIDC_DISPLAY_NAME"} {
		if strings.Contains(fold, `name="v.`+k+`"`) {
			t.Errorf("%s must stay visible, outside the fold", k)
		}
	}
}

// Why (#1116): a locked setting (the container configuration fixes it) shows its value as read-only text and says
// "Set outside the app." The variable name is in the Advanced table of container settings only, where an admin looks for
// it; the field never carries the name. A secret shows that a value is set, never the value, on the field and in the
// table (stars). The table lists the locked fields too, which is where a person who wants to change one finds how.
func TestLockedFieldSaysSetOutsideTheAppAndTheNameIsInAdvanced(t *testing.T) {
	e, _, _, _ := sysEnvWith(t, true, "TASMOFLEET_ADMIN_GROUPS=adm,ops", "TASMOFLEET_OIDC_ISSUER=https://idp.example/o/tf/", "TASMOFLEET_OIDC_CLIENT_SECRET=fake-env-secret-9", "TASMOFLEET_METRICS_TOKEN=fake-env-token-6")
	_, page := e.do(t, "GET", "/settings/system?tab=signin", "admin", nil)
	tab := tabBody(t, page, "signin")
	for _, k := range []string{"ADMIN_GROUPS", "OIDC_ISSUER", "OIDC_CLIENT_SECRET"} {
		field := tab[strings.Index(tab, `data-key="`+k+`"`):]
		field = field[:strings.Index(field, "</div></div>")+1]
		if strings.Contains(field, `name="v.`+k+`"`) || strings.Contains(field, `class="in ro`) {
			t.Errorf("%s: a locked field draws an input or the dashed box: %s", k, field)
		}
		if !strings.Contains(field, "Set outside the app.") || strings.Contains(field, "TASMOFLEET_") {
			t.Errorf("%s: want \"Set outside the app.\" and no variable name: %s", k, field)
		}
	}
	if !strings.Contains(tab, "adm,ops") || !strings.Contains(tab, "https://idp.example/o/tf/") {
		t.Error("a locked field shows its value")
	}
	for _, secret := range []string{"fake-env-secret-9", "fake-env-token-6"} {
		if strings.Contains(page, secret) {
			t.Errorf("%q reached the page", secret)
		}
	}
	_, adv := e.do(t, "GET", "/settings/system?tab=advanced", "admin", nil)
	card := adv[strings.Index(adv, `id="card-container"`):]
	card = card[:strings.Index(card, "</section>")]
	for _, want := range []string{"TASMOFLEET_ADMIN_GROUPS", "TASMOFLEET_OIDC_CLIENT_SECRET", "TASMOFLEET_METRICS_TOKEN", "adm,ops", "***"} {
		if !strings.Contains(card, want) {
			t.Errorf("the container table lacks %q", want)
		}
	}
	if strings.Contains(card, "fake-env") {
		t.Error("a secret value is in the container table")
	}
}

// Why (#1116): the issuer and the client secret lock each other (config.LockNote). With only the issuer set outside the
// app, the secret field is locked while nothing sets it outside the app: "Set outside the app." would be untrue, and
// it would hide the one thing the reader must do (set the secret there too, or single sign-on stays off). The visible
// line says that in plain words and names no variable; the variable names stay in the info popover, and the table of
// container settings lists only what the container really sets.
func TestPartnerLockedFieldSaysWhatToDo(t *testing.T) {
	e, _, _, _ := sysEnvWith(t, true, "TASMOFLEET_OIDC_ISSUER=https://idp.example/o/tf/")
	_, page := e.do(t, "GET", "/settings/system?tab=signin", "admin", nil)
	tab := tabBody(t, page, "signin")
	help := regexp.MustCompile(`(?s)<small class="ufield-help" id="help-OIDC_CLIENT_SECRET">(.*?)</small>`).FindStringSubmatch(tab)
	if help == nil {
		t.Fatal("the locked client secret has no help line")
	}
	if strings.Contains(help[1], "Set outside the app.") || strings.Contains(help[1], "TASMOFLEET_") {
		t.Errorf("the help line is untrue or names a variable: %q", help[1])
	}
	for _, want := range []string{"sign-in provider address", "client secret must be set there too", "single sign-on is off"} {
		if !strings.Contains(help[1], want) {
			t.Errorf("the help line lacks %q: %q", want, help[1])
		}
	}
	if !strings.Contains(tab, "TASMOFLEET_OIDC_CLIENT_SECRET") {
		t.Error("the info popover lost the variable to set")
	}
	_, adv := e.do(t, "GET", "/settings/system?tab=advanced", "admin", nil)
	card := adv[strings.Index(adv, `id="card-container"`):]
	card = card[:strings.Index(card, "</section>")]
	if !strings.Contains(card, "TASMOFLEET_OIDC_ISSUER") {
		t.Error("the container table lacks the issuer the container sets")
	}
	if strings.Contains(card, "TASMOFLEET_OIDC_CLIENT_SECRET") {
		t.Error("the container table lists a secret nothing in the container sets")
	}
}

// Why (#1116, #1115): a message or a typed value inside a closed fold is a save that fails for no visible reason. The
// fold is open exactly while a row in it holds a problem (a refused value, a stored secret to enter again) or its
// setting is the one a refused save asked to confirm: the page then shows what the dialog is about. The server decides it
// on every render from the rows, so the next normal load is closed again and nothing is stored.
func TestAdvancedMappingOpensForAProblem(t *testing.T) {
	e, _, _, _ := sysEnv(t, false)
	r, page := e.do(t, "POST", "/settings/system?tab=signin", "admin", url.Values{"csrf": {"tok"}, "v.OIDC_GROUPS_CLAIM": {"roles"}})
	if r.StatusCode != 403 {
		t.Fatalf("status %d, want the confirmation", r.StatusCode)
	}
	if open, fold := signinFold(t, tabBody(t, page, "signin")); !open || !strings.Contains(fold, `value="roles"`) {
		t.Errorf("a claim waiting for the confirmation is hidden in a closed fold (open=%v)", open)
	}
	// a refused setting outside the fold leaves it closed
	_, page = e.do(t, "POST", "/settings/system?tab=signin", "admin", url.Values{"csrf": {"tok"}, "v.ADMIN_GROUPS": {"root"}})
	if open, _ := signinFold(t, tabBody(t, page, "signin")); open {
		t.Error("the fold opened for a setting that is not in it")
	}
	_, page = e.do(t, "GET", "/settings/system?tab=signin", "admin", nil)
	if open, _ := signinFold(t, tabBody(t, page, "signin")); open {
		t.Error("the fold stayed open on the next load")
	}

	// a refused value and a stored secret to enter again, on rows of the fold
	row := func(key string) sysRow {
		return sysRow{FieldState: sysconfig.FieldState{Field: sysconfig.Field{Key: key}}}
	}
	bad := row("OIDC_SCOPES")
	bad.Err = "not accepted"
	reenter := row("OIDC_NAME_CLAIM")
	reenter.NeedsReentry = true
	for name, rows := range map[string][]sysRow{"error": {bad}, "re-entry": {reenter}, "nothing": {row("OIDC_SCOPES")}} {
		c := sysCard{sysCardDef: sysCardDef{ID: "idp", FoldKeys: []string{"OIDC_SCOPES", "OIDC_NAME_CLAIM"}}, Rows: rows}
		if got, want := (sysPage{}).foldOpen(c), name != "nothing"; got != want {
			t.Errorf("%s: fold open = %v, want %v", name, got, want)
		}
	}
}
