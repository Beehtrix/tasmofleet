package config

import (
	"errors"
	"strings"
	"testing"
)

// Why: Go error chains never reach the browser or the startup log (#1357). A person who types
// "abc" into a number field must read what to enter, not `strconv.Atoi: parsing "abc"` or
// `time: invalid duration "abc"`. config is the only place that parses these values, so the
// plain sentence is made here, once, for the settings page (Set) and for the environment (Load).
func TestParseErrorsAreSentencesNotGoErrors(t *testing.T) {
	tests := []struct {
		name, key, value, hint string
		// envKey is a bootstrap key of the same type: only those are applied from the environment
		// (operational keys are legacy there and never parsed). No bootstrap key is a number.
		envKey string
	}{
		{"on/off", "DISCOVERY_MQTT", "maybe", "Enter true or false.", "LOCAL_LOGIN"},
		{"number", "OTA_PARALLEL", "x", "Enter a whole number, such as 5.", ""},
		{"duration", "POLL_INTERVAL", "abc", "Enter a duration such as 720h (30 days).", "SESSION_IDLE"},
		{"network list", "DEVICE_NETWORKS", "192.168.1.0/24, 10.0.0.300/24", "10.0.0.300/24 is not a network. Enter networks such as 192.168.1.0/24, separated by commas.", "TRUSTED_PROXIES"},
	}
	forbidden := []string{"strconv", "time:", "netip", "ParseAddr", "ParsePrefix", "Parse", "invalid syntax", "invalid duration"}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			check := func(t *testing.T, err error, key, want string) {
				t.Helper()
				if err == nil {
					t.Fatal("no error for a value that is not " + tc.name)
				}
				var ke *KeyError
				if !errors.As(err, &ke) || ke.Key != key {
					t.Fatalf("error does not belong to %s: %v", key, err)
				}
				if got := err.Error(); got != want {
					t.Errorf("text = %q, want exactly %q", got, want)
				}
				for _, bad := range forbidden {
					if strings.Contains(err.Error(), bad) {
						t.Errorf("error text %q carries the Go parser text %q", err.Error(), bad)
					}
				}
			}
			var c Config
			check(t, Set(&c, tc.key, tc.value), tc.key, Prefix+tc.key+": "+tc.hint)

			// The startup path reads the same sentence for an environment variable.
			if tc.envKey != "" {
				_, err := Load(base(t.TempDir(), "TASMOFLEET_"+tc.envKey+"="+tc.value))
				check(t, err, tc.envKey, Prefix+tc.envKey+": "+tc.hint)
			}
		})
	}
}
