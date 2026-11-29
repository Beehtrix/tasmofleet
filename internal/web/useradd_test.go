package web

import (
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/hellwand/tasmofleet/internal/auth"
)

// addUserButton is the add page's "Add user" control, whatever element it is.
var addUserButton = regexp.MustCompile(`<(a|button)\b[^>]*>Add user</(?:a|button)>`)

// stepUpDialog is the add page's "Confirm it's you" dialog, empty when it has none.
func stepUpDialog(body string) string {
	i := strings.Index(body, `<dialog id="users-stepup"`)
	if i < 0 {
		return ""
	}
	return body[i : i+strings.Index(body[i:], "</dialog>")]
}

// Why (#1148, A7-007): "Add user" is an action, so it is a submit button that always sends
// the form. As a link with a dialog (the old step-up variant) it threw the typed form away
// without JavaScript and was announced as a link. When the step-up is due the server answers
// with the dialog open (data-autoopen), carrying the typed values back to the add page: never
// a password, and next names the add page so the confirmation returns there.
func TestAddUserIsAlwaysASubmitButton(t *testing.T) {
	typed := func(kind string, open bool) auth.UsersPageData {
		d := usersFixture()
		d.New, d.Username, d.DisplayName, d.Email, d.Role, d.OTP = true, "lena", "Lena Berg", "lena@example.org", "admin", true
		d.NeedStepUp, d.StepUpKind, d.StepUpOpen = kind != "", kind, open
		if kind == "" {
			d.StepUpKind = auth.StepUpPassword
		}
		return d
	}
	for _, tc := range []struct {
		name string
		d    auth.UsersPageData
	}{
		{"no step-up due", typed("", false)},
		{"local, dialog closed", typed(auth.StepUpPassword, false)},
		{"local, dialog open", typed(auth.StepUpPassword, true)},
		{"SSO, dialog open", typed(auth.StepUpOIDC, true)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := renderUsersPage(t, tc.d)
			m := addUserButton.FindStringSubmatch(body)
			if m == nil || m[1] != "button" || !strings.Contains(m[0], `type="submit"`) || strings.Contains(m[0], "disabled") || strings.Contains(m[0], "data-dialog") {
				t.Fatalf("Add user is not a plain submit button: %q", m)
			}
			if strings.Contains(body, `<a class="btn btn-primary" href="/tf/users"`) {
				t.Error("a link styled as the primary button is left on the add page")
			}
			dlg := stepUpDialog(body)
			if !tc.d.StepUpOpen {
				// nothing on the page opens it, and its hidden copies of the fields would only shadow the form
				if dlg != "" {
					t.Error("a step-up dialog the page never opens")
				}
				return
			}
			if !strings.Contains(dlg, "data-autoopen") {
				t.Error("the answer to a refused Add user does not open the dialog")
			}
			if strings.Count(dlg, `name="next"`) != 1 || !strings.Contains(dlg, `name="next" value="/users/new"`) {
				t.Errorf("the dialog must return to the add page, next exactly once: %s", dlg)
			}
			for _, secret := range []string{`name="password"`, `name="confirm"`, `type="hidden" name="current"`} {
				if strings.Contains(dlg, secret) {
					t.Errorf("the dialog carries %s", secret)
				}
			}
			if tc.d.StepUpKind == auth.StepUpOIDC {
				// the IdP round trip keeps nothing on the server: the add page comes back empty
				if strings.Contains(dlg, `value="lena"`) {
					t.Error("the SSO dialog carries form values it cannot bring back")
				}
				return
			}
			for _, kept := range []string{`name="username" value="lena"`, `name="display_name" value="Lena Berg"`,
				`name="email" value="lena@example.org"`, `name="role" value="admin"`, `name="otp" value="1"`} {
				if !strings.Contains(dlg, `<input type="hidden" `+kept) {
					t.Errorf("the dialog does not carry %s back", kept)
				}
			}
		})
	}
	// Set an initial password: no otp field, so the add page comes back with that choice.
	d := typed(auth.StepUpPassword, true)
	d.OTP = false
	if dlg := stepUpDialog(renderUsersPage(t, d)); strings.Contains(dlg, `name="otp"`) {
		t.Error("the dialog chose a temporary password the admin did not choose")
	}
	// The list and the user page keep their own dialog: back to /users, never opened by itself.
	list := usersFixture()
	list.NeedStepUp, list.StepUpKind, list.StepUpOpen = true, auth.StepUpOIDC, true
	if dlg := stepUpDialog(renderUsersPage(t, list)); !strings.Contains(dlg, `name="next" value="/users"`) || strings.Contains(dlg, "data-autoopen") {
		t.Errorf("the list's step-up dialog changed: %s", dlg)
	}
}

// Why (#1148, A7-008): a proxy admin can never confirm a change, so a form they can fill in
// but never send only wastes their typing. The add page says why and leads back to the list.
func TestViewOnlyAddUserPageHasNoForm(t *testing.T) {
	d := usersFixture()
	d.New, d.ViewOnly, d.StepUpKind = true, true, ""
	body := renderUsersPage(t, d)
	if strings.Contains(body, `action="/tf/users"`) || strings.Contains(body, `name="username"`) || addUserButton.MatchString(body) {
		t.Error("the view-only add page still renders the form")
	}
	if !strings.Contains(body, "View only.") || !regexp.MustCompile(`<a class="btn[^"]*" href="/tf/users">Back to users</a>`).MatchString(body) {
		t.Error("the view-only add page lacks the reason or the way back")
	}
}

// displayNameLabel is the label of the display_name input.
var displayNameLabel = regexp.MustCompile(`<span class="ufield-label">([^<]*)</span>\s*<input name="display_name"`)

// Why (#1148, A7-009): one field has one name. The add form, the own account, the user page and
// the first-run setup all call it "Display name", the name SSO users see for the same thing.
func TestDisplayNameLabels(t *testing.T) {
	pages := NewPages()
	setupWith(t, func(d *Deps) { d.Pages = pages })
	account := renderAccountPage(t, pages, func(w http.ResponseWriter, r *http.Request) {
		pages.ChangePassword(w, r, http.StatusOK, auth.PasswordPageData{BasePath: "/tf", CSRFToken: "tok", Local: true, DisplayName: "Ada Admin"})
	})
	forms := map[string]string{
		"add user": renderUsersPage(t, auth.UsersPageData{BasePath: "/tf", CSRFToken: "tok", New: true, OTP: true, StepUpKind: auth.StepUpPassword}),
		"account":  account,
		"user page": userDetailBody(t, auth.UserDetailData{BasePath: "/tf", CSRFToken: "tok", Self: "local:admin",
			User: auth.UserRow{Subject: "local:ops", Name: "ops", Method: auth.MethodLocal, Role: "operator"}, Guards: allowed}),
		"setup": setupAccountBody(t, auth.SetupAccountData{}),
	}
	for name, body := range forms {
		m := displayNameLabel.FindStringSubmatch(body)
		if m == nil || m[1] != "Display name" {
			t.Errorf("%s: the display name input is labelled %q", name, m)
		}
	}
	if strings.Contains(account, "<dt>Name</dt>") || !strings.Contains(account, "<dt>Display name</dt>") {
		t.Error("the account's profile names the field differently from its form")
	}
}

// Why (#1148, A7-009): the second line of a user row adds what the first does not say. It
// repeated the name ("maren" over "maren · —") and showed a bare dash for a missing address.
func TestUsersListSubLine(t *testing.T) {
	d := usersFixture()
	d.Users = append(d.Users,
		auth.UserRow{Subject: "local:maren", Name: "maren", Method: auth.MethodLocal, Role: "operator", Guards: allowed},
		auth.UserRow{Subject: "local:lena", Name: "lena", DisplayName: "Lena Berg", Email: "lena@example.org", Method: auth.MethodLocal, Role: "operator", Guards: allowed},
		auth.UserRow{Subject: "local:kai", Name: "kai", Email: "kai@example.org", Method: auth.MethodLocal, Role: "operator", Guards: allowed},
		auth.UserRow{Subject: "local:jo", Name: "jo", DisplayName: "Jo Weber", Method: auth.MethodLocal, Role: "operator", Guards: allowed})
	v := usersViewOf(d, time.Now(), func(s string) string { return s })
	want := map[string]string{"maren": "", "Lena Berg": "lena · lena@example.org", "kai": "kai@example.org", "Jo Weber": "jo"}
	for _, r := range v.Rows {
		if w, ok := want[r.Name]; ok && r.Sub != w {
			t.Errorf("%s: second line %q, want %q", r.Name, r.Sub, w)
		}
	}
	body := renderUsersPage(t, d)
	if strings.Contains(body, "· —") || strings.Contains(body, `<span class="urow-sub"></span>`) {
		t.Error("the list shows a bare dash or an empty second line")
	}
}
