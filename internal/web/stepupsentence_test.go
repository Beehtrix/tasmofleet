package web

import (
	"html"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/hellwand/tasmofleet/internal/auth"
	"github.com/hellwand/tasmofleet/internal/sysconfig"
)

var stepUpTagRe = regexp.MustCompile(`<[^>]*>`)

// stepUpSentence is the text of the dialog's explanation (its first paragraph), as a reader sees it: no
// markup, one space between words. It fails the test when the page has no such dialog.
func stepUpSentence(t *testing.T, body, id string) string {
	t.Helper()
	i := strings.Index(body, `<dialog id="`+id+`"`)
	if i < 0 {
		t.Fatalf("no step-up dialog %q on the page", id)
	}
	rest := body[i:]
	j := strings.Index(rest, `<p class="udlg-body">`)
	if j < 0 || j > strings.Index(rest, "</dialog>") {
		t.Fatalf("dialog %q has no explanation", id)
	}
	rest = rest[j:]
	rest = rest[:strings.Index(rest, "</p>")]
	return strings.Join(strings.Fields(html.UnescapeString(stepUpTagRe.ReplaceAllString(rest, ""))), " ")
}

const (
	again       = " You will not be asked again for 5 minutes."
	byPasswd    = " asks for your password once."
	snapshotAsk = "To download a snapshot of the database, TasmoFleet" + byPasswd + again
)

// Why (#1116, A6-009): the dialog is read in one breath, "To change <field> (<Tab> tab) TasmoFleet asks for your password
// once." A free text glued into the old sentence read "Changing Admin groups, Sign-in mode ... is an admin action. Sign
// in again", and for a step-up that changes no field "To change Downloading a snapshot". Every place that opens the
// dialog must therefore give a sentence that is grammatical on its own: a field and its tab where the action is a
// settings change (the FIRST protected field, in the order the page shows them), a whole action where it changes no
// field. Who confirms and when does not change: only the words do.
func TestEveryStepUpDialogIsOneSentence(t *testing.T) {
	const saved = "To change Client ID (Sign-in tab) TasmoFleet"
	signin := url.Values{"csrf": {"tok"}, "v.ADMIN_GROUPS": {"root"}, "v.OIDC_CLIENT_ID": {"app"}}
	for _, c := range []struct {
		name, method, path, dialog, want string
		form                             url.Values
		idp                              string // the identity provider's button name, set before the request
		oidc                             bool   // the viewer signed in at the identity provider
	}{
		// two protected fields were changed: the sentence names the first one the page shows (the identity provider card
		// comes before the roles card), not the first one alphabetically
		{name: "settings save, local", method: "POST", path: "/settings/system?tab=signin", form: signin, dialog: "stepup", want: saved + byPasswd + again},
		{name: "settings save from another tab", method: "POST", path: "/settings/system?tab=general", form: signin, dialog: "stepup", want: saved + byPasswd + again},
		{name: "settings save, single sign-on", method: "POST", path: "/settings/system?tab=signin", form: signin, oidc: true, idp: "Authentik", dialog: "stepup",
			want: saved + " asks you to sign in with Authentik once." + again},
		{name: "the card order decides, not the alphabet", method: "POST", path: "/settings/system?tab=signin", dialog: "stepup",
			form: url.Values{"csrf": {"tok"}, "v.OIDC_CLIENT_SECRET": {"x"}, "v.OIDC_ISSUER": {"https://idp.example/"}}, want: "To change Sign-in provider address (Sign-in tab) TasmoFleet" + byPasswd + again},
		{name: "reset", method: "POST", path: "/settings/system/reset", form: url.Values{"csrf": {"tok"}}, dialog: "stepup",
			want: "To reset all settings, TasmoFleet" + byPasswd + again},
		{name: "wrong password on the settings page", method: "POST", path: "/settings/system/stepup?tab=signin", form: url.Values{"csrf": {"tok"}, "current": {"wrong"}}, dialog: "stepup",
			want: "To change the sign-in settings, TasmoFleet" + byPasswd + again},
		// Why: after a wrong password on the Snapshots page the dialog said "Changing the sign-in settings", which is untrue there
		{name: "wrong password on the snapshots page", method: "POST", path: "/settings/system/snapshots/stepup", form: url.Values{"csrf": {"tok"}, "current": {"wrong"}}, dialog: "stepup", want: snapshotAsk},
		{name: "snapshot download", method: "POST", path: "/settings/system/snapshot", form: url.Values{"csrf": {"tok"}}, dialog: "stepup", want: snapshotAsk},
		{name: "snapshot download, single sign-on", method: "POST", path: "/settings/system/snapshot", form: url.Values{"csrf": {"tok"}}, oidc: true, idp: "Keycloak", dialog: "stepup",
			want: "To download a snapshot of the database, TasmoFleet asks you to sign in with Keycloak once." + again},
		// the Device backups page draws the same dialog (fleetbackups.templ)
		{name: "wrong password on the device backups page", method: "POST", path: "/devices/backups/stepup", form: url.Values{"csrf": {"tok"}, "current": {"wrong"}}, dialog: "stepup",
			want: "To continue, TasmoFleet" + byPasswd + again},
		{name: "style guide sample", method: "GET", path: "/styleguide", dialog: "sg-stepup",
			want: "To change a user’s role, TasmoFleet asks you to sign in with Authentik once." + again},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := snapSetup(t, false)
			if c.idp != "" {
				if _, err := s.svc.Apply(t.Context(), sysconfig.Request{Actor: "admin", StepUp: sysconfig.StepUp{Done: true, Possible: true},
					Values: map[string]string{"OIDC_DISPLAY_NAME": c.idp}}); err != nil {
					t.Fatal(err)
				}
			}
			var hdr []string
			if c.oidc {
				hdr = []string{"X-Test-Method", "oidc"}
			}
			_, body := s.do(t, c.method, c.path, "admin", c.form, hdr...)
			if got := stepUpSentence(t, body, c.dialog); got != c.want {
				t.Errorf("the dialog says\n  %q\nwant\n  %q", got, c.want)
			}
		})
	}
}

// Why (#1116): the dialogs of the users pages (list, add page, one user's page) ask in the same words: "To change users",
// "To add a user", "To change <name>'s account", with the identity provider's name where the viewer signs in there.
func TestUsersPagesStepUpSentences(t *testing.T) {
	for _, c := range []struct{ kind, how string }{
		{auth.StepUpPassword, "asks for your password once."},
		{auth.StepUpOIDC, "asks you to sign in with Authentik once."},
	} {
		t.Run(c.kind, func(t *testing.T) {
			ask := ", TasmoFleet " + c.how + again
			list := usersFixture()
			list.NeedStepUp, list.StepUpKind, list.IdP = true, c.kind, "Authentik"
			if got, want := stepUpSentence(t, renderUsersPage(t, list), "users-stepup"), "To change users"+ask; got != want {
				t.Errorf("users list: %q, want %q", got, want)
			}
			add := usersFixture()
			add.New, add.NeedStepUp, add.StepUpOpen, add.StepUpKind, add.IdP = true, true, true, c.kind, "Authentik"
			if got, want := stepUpSentence(t, renderUsersPage(t, add), "users-stepup"), "To add a user"+ask; got != want {
				t.Errorf("add user: %q, want %q", got, want)
			}
			// a name that ends in s takes the apostrophe alone (possessive)
			for name, want := range map[string]string{"anna": "To change anna’s account", "ops": "To change ops’ account"} {
				one := auth.UserDetailData{BasePath: "/tf", CSRFToken: "tok", Self: "local:admin", NeedStepUp: true, StepUpKind: c.kind, IdP: "Authentik", Guards: allowed,
					User: auth.UserRow{Subject: "local:" + name, Name: name, Method: auth.MethodLocal, Role: "operator"}}
				if got := stepUpSentence(t, userDetailBody(t, one), "users-stepup"); got != want+ask {
					t.Errorf("user page of %s: %q, want %q", name, got, want+ask)
				}
			}
		})
	}
}

// Why: a new caller that glues a gerund into the dialog again ("Changing ...") must fail here, not in a screenshot review.
// The rendered sentences above prove the callers that exist; this proves that no file builds a dialog that the tests do
// not cover, and that no whole-action text starts with a capital or a gerund.
func TestStepUpCallersAreAllCovered(t *testing.T) {
	covered := map[string]bool{"pages.go": true, "sysconfig.go": true, "styleguide.templ": true}
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	callRe := regexp.MustCompile(`stepUpOf\([^"\n]*"([^"]*)"`)
	for _, f := range files {
		n := f.Name()
		if f.IsDir() || strings.HasSuffix(n, "_test.go") || strings.HasSuffix(n, "_templ.go") || (!strings.HasSuffix(n, ".go") && !strings.HasSuffix(n, ".templ")) {
			continue
		}
		src, err := os.ReadFile(n)
		if err != nil {
			t.Fatal(err)
		}
		text := string(src)
		if strings.Contains(text, "StepUpData{") && !covered[n] {
			t.Errorf("%s builds a step-up dialog that TestEveryStepUpDialogIsOneSentence does not render: add its page to the table", n)
		}
		for _, m := range callRe.FindAllStringSubmatch(text, -1) {
			first, _, _ := strings.Cut(m[1], " ")
			if first == "" || first[0] < 'a' || first[0] > 'z' || strings.HasSuffix(first, "ing") {
				t.Errorf("%s: stepUpOf(..., %q) must start with a lowercase verb (\"change\", \"add\"): the dialog says \"To <what>, TasmoFleet asks ...\"", n, m[1])
			}
		}
	}
}
