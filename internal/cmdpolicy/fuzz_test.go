package cmdpolicy

import (
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/hellwand/tasmofleet/internal/model"
)

var statusZero = regexp.MustCompile(`(?i)^status(\+|-)?(0+|off|0x0*)$`)

// FuzzPolicy states the invariants the console relies on, for any input:
//
//   - an operator can send only read/operator class commands;
//   - nothing that can chain a second command is sendable, except a Backlog;
//   - the text that is sent (Canonical) is judged the same as the original;
//   - Status 0 in any spelling is never sendable without its warning;
//   - Redacted shows arguments only for known-harmless commands, and a
//     malformed line only as RejectedText;
//   - unknown or low roles get nothing;
//   - the console's confirmation (ConfirmText, #1329) shows the command that is sent or masks it: without the mask it
//     is exactly Canonical, and no word of a part that has arguments is a secret name, nor does it hold an escape.
func FuzzPolicy(f *testing.F) {
	for _, s := range []string{
		"Power ON;Reset 1", "Power ON%3BReset 1", "Power%3BReset", "Power ON\nReset 1", "Power\tON",
		"Power ON\u037eReset 1", "Power ON\uff1bReset 1", "Backlog Power ON", "Backlog0 x", "Json {\"Status\":0}",
		"Backlog Power ON; Reset 1", "Backlog Power ON;\u037eReset", "Backlog MqttPassword s3cret; Power ON",
		"Status 0", "Status0", "Status 00", "Status +0", "Status 0x0", "Status off", "Status 2", "Status 11",
		"Restart 1", "Restart 2", "Reset 1", "Upgrade 1", "OtaUrl x", "Power1 TOGGLE", "Power0 ON", "Power9 ON",
		"SetOption19 1", "SO19", "MqttPassword x", "Rule1 ON x DO y ENDON", "Publish a b", "WebSend [h] Power ON",
		"Wifi 0", "WebServer off", "SaveData", "FriendlyName1 Küche", "", "   ", "\x00", "\xff\xfe",
		strings.Repeat("a", 300), "Power ON\u202eNO", "Power\u200b ON", "Rule1 password=hunter2",
		"MqttTLS 1", "mqtttls7 0", "SetOption0103 1", "Backlog Power ON; MqttTLSFingerprint 0",
		"MqttHost mqtt.example.lan", "MqttHost u:p@h", "Rule1 ON x DO Mqtt_User y ENDON", "Backlog Topic a; BacklogWiFiTest x",
		"WebSend [h] /cm?cmnd=Web%50assword x", `Json {"Web\u0050assword":1}`, "Backlog Topic   a;Topic b",
		"BACklogWiFiTest 0",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, cmd string) {
		v, cerr := Classify(cmd)
		if v.Class < ClassRead || v.Class > ClassForbidden {
			t.Fatalf("Classify(%q) has class %d", cmd, v.Class)
		}
		if red := Redacted(cmd); errors.Is(cerr, ErrInvalid) && red != RejectedText {
			t.Fatalf("malformed %q logged as %q", cmd, red)
		}
		for _, bad := range []model.Role{model.RoleNone, -1, model.RoleAdmin + 1, 99} {
			if _, err := Authorize(cmd, bad); err == nil {
				t.Fatalf("role %d may send %q", bad, cmd)
			}
		}
		for _, role := range []model.Role{model.RoleOperator, model.RoleAdmin} {
			vv, err := Authorize(cmd, role)
			if err != nil {
				continue
			}
			if vv.Class == ClassForbidden {
				t.Fatalf("forbidden %q authorised for role %d", cmd, role)
			}
			if role == model.RoleOperator && vv.Class != ClassRead && vv.Class != ClassOperator {
				t.Fatalf("operator may send %v command %q", vv.Class, cmd)
			}
			send, _, err := Prepare(cmd, role, PrepareOpts{})
			if err != nil {
				t.Fatalf("Authorize ok but Prepare failed for %q: %v", cmd, err)
			}
			// Only a Backlog may carry ';', and then only the ASCII one.
			if strings.ContainsAny(send, "\r\n\t\x00\x7f") || strings.Contains(strings.ToLower(send), "%3b") {
				t.Fatalf("sendable %q carries a separator: %q", cmd, send)
			}
			head, _, _ := strings.Cut(send, " ")
			if strings.Contains(send, ";") && !strings.EqualFold(strings.TrimRight(head, "0123456789"), "backlog") {
				t.Fatalf("%q chains commands without being a Backlog: %q", cmd, send)
			}
			again, aerr := Classify(send)
			if aerr != nil || again != vv {
				t.Fatalf("canonical %q of %q is judged differently: %+v %v", send, cmd, again, aerr)
			}
			// Status 0 in any spelling must never be sent without its warning.
			tok, rest, _ := strings.Cut(send, " ")
			if strings.EqualFold(strings.TrimRight(tok, "0123456789"), "status") && statusZero.MatchString(tok+strings.ReplaceAll(rest, " ", "")) && vv.Confirm == "" {
				t.Fatalf("Status 0 sendable without a warning as %q", send)
			}
			// Operators keep to the operator set.
			if role == model.RoleOperator && vv.Confirm != "" {
				t.Fatalf("operator may send %q with a consequence %q", send, vv.Confirm)
			}
		}
		if conf := ConfirmText(cmd); cerr != nil && conf != RejectedText {
			t.Fatalf("malformed %q confirmed as %q", cmd, conf)
		} else if cerr == nil && !strings.Contains(conf, mask) {
			if canon, _ := Canonical(cmd); conf != canon {
				t.Fatalf("ConfirmText(%q) = %q shows neither what is sent (%q) nor a mask", cmd, conf, canon)
			}
			confirmShowsNoSecret(t, cmd, conf)
		}
		if cerr == nil {
			p, _ := parse(cmd)
			c := v.Class
			shown := Redacted(cmd)
			if p.args != "" && p.base != "backlog" && c != ClassRead && c != ClassOperator && !loggedArgs[p.base] && shown != p.name+" ***" {
				t.Fatalf("arguments of %q leak into %q", cmd, shown)
			}
		}
	})
}

var (
	confirmWords     = regexp.MustCompile(`[A-Za-z0-9]+`)
	confirmWordsJoin = regexp.MustCompile(`[A-Za-z0-9_-]+`)
	confirmEscape    = regexp.MustCompile(`\\|%[0-9A-Fa-f]{2}`)
)

// confirmShowsNoSecret fails when conf, a ConfirmText of cmd shown without a mask, holds a secret word or an escape
// in a part that has arguments (a Backlog part by part, as the device runs it). A bare name has nothing to hide. Only
// the parts of a real Backlog lose a glued Backlog prefix: a single command such as BACklogWiFiTest is an unknown name
// to the device (exact match), not a Backlog, so it hides nothing.
func confirmShowsNoSecret(t *testing.T, cmd, conf string) {
	t.Helper()
	parts, backlog := []string{conf}, false
	if head, args, _ := strings.Cut(conf, " "); strings.EqualFold(strings.TrimRight(head, "0123456789"), "backlog") {
		parts, backlog = strings.Split(args, ";"), true
	}
	for _, part := range parts {
		if backlog {
			part = stripBacklogPrefix(part)
		}
		if !strings.Contains(part, " ") {
			continue
		}
		if confirmEscape.MatchString(part) {
			t.Fatalf("ConfirmText(%q) = %q shows text that is decoded before it runs", cmd, conf)
		}
		for _, w := range append(confirmWords.FindAllString(part, -1), confirmWordsJoin.FindAllString(part, -1)...) {
			if SecretName(w) {
				t.Fatalf("ConfirmText(%q) = %q shows the secret word %q", cmd, conf, w)
			}
		}
	}
}
