package sysconfig

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/hellwand/tasmofleet/internal/store"
)

// Why (#1361): the admin changes the broker and types the stored password again in the same form. The
// typed value equals the stored one, so it used to count as "no change": the row kept the old broker
// as its target, the start-time binding then dropped the password, and the new broker was used
// anonymously with no hint on the page. A secret typed for a new target must reach that target.
func TestRetypedSameSecretWithNewBroker(t *testing.T) {
	st := newMem()
	st.rows["MQTT_URL"] = store.SystemSetting{Key: "MQTT_URL", Value: "tcp://broker.lan:1883"}
	s, _ := newSvc(t, st)
	ctx := context.Background()
	if _, err := s.Apply(ctx, Request{Actor: "a", StepUp: stepped, Values: map[string]string{"MQTT_PASSWORD": "pw1"}}); err != nil {
		t.Fatal(err)
	}
	_, err := s.Apply(ctx, Request{Actor: "a", StepUp: stepped, Values: map[string]string{"MQTT_URL": "tcp://other.lan:1883", "MQTT_PASSWORD": "pw1"}})
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	got := s.Snapshot()
	t.Logf("url=%q password=%q row target=%q skipped=%v", got.MQTTURL, got.MQTTPassword, st.rows["MQTT_PASSWORD"].Target, s.skipped)
	if got.MQTTPassword != "pw1" || !strings.Contains(st.rows["MQTT_PASSWORD"].Target, "other.lan") {
		t.Fatalf("typed password dropped at new broker")
	}
}

// Why (#1361, #249): every stored secret is bound to its target (secretTargets). When the admin moves
// the target and types the secret again with the value it already had, the secret must be stored
// for the NEW target: otherwise the broker, the identity provider, the webhook or the mail server is
// used without the secret the admin just typed, silently, and after a restart the page asks for it
// again. The save must still audit the secret masked, never in clear (S6/S7). The control rows keep
// the fix from over-reaching: retyping a secret for an unchanged target is no change (#988), and a
// secret still never follows a target it was not entered for.
func TestRetypedSameSecretWithNewTargetIsBoundToIt(t *testing.T) {
	oidcEnv := []string{"TASMOFLEET_PUBLIC_URL=https://tf.example"}
	cases := []struct {
		name   string
		env    []string
		key    string
		secret string
		first  map[string]string // the save that stores the secret for its first target
		move   map[string]string // the new target; the same secret is typed again on top
		reuse  []string
	}{
		{
			name: "MQTT password with a new broker", key: "MQTT_PASSWORD", secret: "fake-pw-1361",
			first: map[string]string{"MQTT_URL": "tcp://broker.lan:1883"},
			move:  map[string]string{"MQTT_URL": "tcp://other.lan:1883"},
		},
		{
			name: "MQTT password with a new broker and keep ticked", key: "MQTT_PASSWORD", secret: "fake-pw-1361",
			first: map[string]string{"MQTT_URL": "tcp://broker.lan:1883"},
			move:  map[string]string{"MQTT_URL": "tcp://other.lan:1883"},
			reuse: []string{"MQTT_PASSWORD"},
		},
		{
			name: "OIDC client secret with a new issuer", env: oidcEnv, key: "OIDC_CLIENT_SECRET", secret: "fake-oidc-1361",
			first: map[string]string{"OIDC_ISSUER": "https://idp.example/", "OIDC_CLIENT_ID": "id"},
			move:  map[string]string{"OIDC_ISSUER": "https://idp2.example/"},
		},
		{
			name: "webhook secret with a new address", key: "NOTIFY_WEBHOOK_SECRET", secret: "fake-hook-1361",
			first: map[string]string{"NOTIFY_WEBHOOK_URL": "http://hass.lan:8123/api/webhook/a", "NOTIFY_WEBHOOK_AUTH": "header"},
			move:  map[string]string{"NOTIFY_WEBHOOK_URL": "http://hass.lan:8123/api/webhook/b"},
		},
		{
			name: "mail password with a new host", key: "NOTIFY_SMTP_PASSWORD", secret: "fake-smtp-1361",
			first: map[string]string{"NOTIFY_SMTP_HOST": "mail.lan", "NOTIFY_SMTP_USER": "u"},
			move:  map[string]string{"NOTIFY_SMTP_HOST": "mail2.lan"},
		},
		{
			name: "mail password with a new user", key: "NOTIFY_SMTP_PASSWORD", secret: "fake-smtp-1361",
			first: map[string]string{"NOTIFY_SMTP_HOST": "mail.lan", "NOTIFY_SMTP_USER": "u"},
			move:  map[string]string{"NOTIFY_SMTP_USER": "other"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			st := newMem()
			s, aud := newSvc(t, st, tc.env...)
			first := map[string]string{tc.key: tc.secret}
			for k, v := range tc.first {
				first[k] = v
			}
			if _, err := s.Apply(ctx, Request{Actor: "a", StepUp: stepped, Values: first}); err != nil {
				t.Fatalf("first save: %v", err)
			}
			move := map[string]string{tc.key: tc.secret}
			for k, v := range tc.move {
				move[k] = v
			}
			if _, err := s.Apply(ctx, Request{Actor: "a", StepUp: stepped, Values: move, Reuse: tc.reuse}); err != nil {
				t.Fatalf("save with the new target: %v", err)
			}
			now := s.Snapshot()
			if got := secretValue(now, tc.key); got != tc.secret {
				t.Errorf("effective %s = %q, want the value just typed", tc.key, got)
			}
			if row, want := st.rows[tc.key], secretTargets[tc.key](now); row.Target != want {
				t.Errorf("stored %s is bound to %q, want the new target %q", tc.key, row.Target, want)
			}
			if bound, ok := s.mismatch[tc.key]; ok {
				t.Errorf("%s recorded as entered for another target (%q)", tc.key, bound)
			}
			if why, ok := s.skipped[tc.key]; ok {
				t.Errorf("%s marked skipped: %v", tc.key, why)
			}
			detail := aud.last().Detail
			if strings.Contains(detail, tc.secret) {
				t.Fatalf("the audit carries the secret in clear: %s", detail)
			}
			var d struct {
				Changes []struct{ Key, Old, New string }
			}
			if err := json.Unmarshal([]byte(detail), &d); err != nil {
				t.Fatalf("audit detail %q: %v", detail, err)
			}
			listed := false
			for _, c := range d.Changes {
				if c.Key == tc.key {
					listed = true
					if c.Old != "***" || c.New != "***" {
						t.Errorf("audit shows %s as %q -> %q, want masked", tc.key, c.Old, c.New)
					}
				}
			}
			if !listed {
				t.Errorf("the audit does not list the rewritten %s: %s", tc.key, detail)
			}

			// After a restart the stored binding alone decides: the secret is used and nothing asks
			// for it again.
			r, _ := newSvc(t, st, tc.env...)
			if got := secretValue(r.Snapshot(), tc.key); got != tc.secret {
				t.Errorf("after a restart %s = %q, want the value typed for the new target", tc.key, got)
			}
			if _, ok := r.mismatch[tc.key]; ok {
				t.Errorf("after a restart %s is bound to another target", tc.key)
			}
			if why, ok := r.Skipped()[tc.key]; ok {
				t.Errorf("after a restart the page asks for %s again: %s", tc.key, why)
			}
		})
	}

	t.Run("the same secret with an unchanged target writes nothing", func(t *testing.T) {
		ctx := context.Background()
		st := newMem()
		s, aud := newSvc(t, st)
		if _, err := s.Apply(ctx, Request{Actor: "a", StepUp: stepped, Values: map[string]string{"MQTT_URL": "tcp://broker.lan:1883", "MQTT_PASSWORD": "fake-pw-1361"}}); err != nil {
			t.Fatal(err)
		}
		before, events := st.rows["MQTT_PASSWORD"], len(aud.ev)
		res, err := s.Apply(ctx, Request{Actor: "b", StepUp: stepped, Values: map[string]string{"MQTT_URL": "tcp://broker.lan:1883", "MQTT_PASSWORD": "fake-pw-1361"}})
		if err != nil || len(res.Changes) != 0 {
			t.Fatalf("an unchanged form is no change (#988): %+v %v", res, err)
		}
		if st.rows["MQTT_PASSWORD"] != before || len(aud.ev) != events {
			t.Fatalf("an unchanged form rewrote the secret or audited a change: %+v, %d events", st.rows["MQTT_PASSWORD"], len(aud.ev)-events)
		}
	})

	t.Run("a secret not typed again does not follow a new address", func(t *testing.T) {
		ctx := context.Background()
		st := newMem()
		s, _ := newSvc(t, st)
		if _, err := s.Apply(ctx, Request{Actor: "a", Values: map[string]string{"NOTIFY_WEBHOOK_URL": "http://hass.lan:8123/api/webhook/a", "NOTIFY_WEBHOOK_AUTH": "header", "NOTIFY_WEBHOOK_SECRET": "fake-hook-1361"}}); err != nil {
			t.Fatal(err)
		}
		before := st.rows["NOTIFY_WEBHOOK_SECRET"]
		_, err := s.Apply(ctx, Request{Actor: "a", Values: map[string]string{"NOTIFY_WEBHOOK_URL": "http://evil.example/h"}})
		var ve *ValidationError
		if !errors.As(err, &ve) || ve.Fields["NOTIFY_WEBHOOK_SECRET"] == "" {
			t.Fatalf("a new address without the secret must be refused: %v", err)
		}
		if st.rows["NOTIFY_WEBHOOK_SECRET"] != before || s.Snapshot().NotifyWebhookURL != "http://hass.lan:8123/api/webhook/a" {
			t.Fatalf("a refused save changed the stored secret or the address")
		}
	})

	t.Run("the OIDC client secret typed again is still not kept for a new issuer", func(t *testing.T) {
		ctx := context.Background()
		st := newMem()
		s, _ := newSvc(t, st, oidcEnv...)
		if _, err := s.Apply(ctx, Request{Actor: "a", StepUp: stepped, Values: map[string]string{"OIDC_ISSUER": "https://idp.example/", "OIDC_CLIENT_ID": "id", "OIDC_CLIENT_SECRET": "fake-oidc-1361"}}); err != nil {
			t.Fatal(err)
		}
		before := st.rows["OIDC_CLIENT_SECRET"]
		_, err := s.Apply(ctx, Request{Actor: "a", StepUp: stepped, Values: map[string]string{"OIDC_ISSUER": "https://idp2.example/", "OIDC_CLIENT_SECRET": "fake-oidc-1361"}, Reuse: []string{"OIDC_CLIENT_SECRET"}})
		var ve *ValidationError
		if !errors.As(err, &ve) || ve.Fields["OIDC_CLIENT_SECRET"] == "" {
			t.Fatalf("keeping the client secret for a new issuer must be refused: %v", err)
		}
		if st.rows["OIDC_CLIENT_SECRET"] != before {
			t.Fatalf("a refused save rewrote the client secret: %+v", st.rows["OIDC_CLIENT_SECRET"])
		}
	})
}
