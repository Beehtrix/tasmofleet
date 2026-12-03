package cmdpolicy

import "testing"

// Why (#1492): the bulk result says "Settings changed" or "Done" by what a command does. A Backlog is classed as
// one admin command, so it said "Done" even when a part stored a value. Every part of a Backlog counts; a part that
// only switches a relay, waits, restarts, or reads changes no setting.
func TestChangesSettings(t *testing.T) {
	for cmd, want := range map[string]bool{
		"TelePeriod 60":                           true,
		"SetOption19 0":                           true,
		"Template {\"NAME\":\"x\",\"GPIO\":[0]}":  true,
		"Backlog TelePeriod 60; Power1 on":        true,
		"Backlog Power1 on; TelePeriod 60":        true, // not only the first part
		"Backlog0 Power1 on; TelePeriod 60":       true,
		"Backlog Backlog TelePeriod 60":           true,
		"Backlog Power1 off; Delay 10; Power1 on": false,
		"Backlog Status 5; Status 11":             false,
		"Backlog TelePeriod; Power1 on":           false, // a bare name only reads
		"Backlog Restart 1":                       false,
		"Backlog":                                 false,
		"Backlog Power0 off; Delay 10; Power0 on": false, // admin-only for the role gate, still only relays
		"Power0 off":                              false,
		"Power9 on":                               false,
		"Power1 off":                              false,
		"Restart 1":                               false,
		"Delay 10":                                false,
		"Status 2":                                false,
		"Status 12":                               false, // admin only for the role gate, still a query
		"Backlog Status 12; Power1 on":            false,
		"Status 0":                                false,
		"TelePeriod":                              false,
		"GroupTopic":                              false, // reads when bare, though not a query name
		"":                                        false,
		"TelePeriod 60\x00":                       false, // refused by the policy: never sent
	} {
		if got := ChangesSettings(cmd); got != want {
			t.Errorf("ChangesSettings(%q) = %v, want %v", cmd, got, want)
		}
	}
}
