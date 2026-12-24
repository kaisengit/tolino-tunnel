package main

import (
	"errors"
	"strings"
	"testing"
)

func TestClearEndpoint(t *testing.T) {
	const host = "192.0.2.3"
	const suffix = " via 192.0.2.1 dev wlan0 metric 42761"
	const row = host + suffix
	for _, tc := range []struct {
		name, first, second string
		ok, deleted         bool
	}{
		{"removed", row, "", true, true},
		{"already gone", "", "", true, false},
		{"different gateway", host + " via 192.0.2.2 dev wlan0 metric 42761", "", true, false},
		{"different device", host + " via 192.0.2.1 dev wlan1 metric 42761", "", true, false},
		{"another metric", row + "0", "", true, false},
		{"malformed", "unknown", "", false, false},
		{"read failure", "error", "", false, false},
		{"readback failure", row, "error", false, true},
		{"still present", row, row, false, true},
		{"mixed", row + "0\n" + row, row + "0", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			deleted := false
			got := clearEndpoint(strings.Fields(host+"/32"+suffix), func(args ...string) (string, error) {
				switch strings.Join(args, " ") {
				case "-4 route del " + host + "/32" + suffix:
					deleted = true
					return "", errors.New("possible race")
				case "-4 route show exact " + host + "/32":
					line := tc.first
					if deleted {
						line = tc.second
					}
					if line == "error" {
						return "", errors.New("lookup failed")
					}
					return line, nil
				default:
					t.Fatal(args)
					return "", nil
				}
			})
			if got != tc.ok || deleted != tc.deleted {
				t.Fatal(got, deleted)
			}
		})
	}
}
func TestDirectIPv6(t *testing.T) {
	n := 0
	ok := clearEndpoint(strings.Fields("2001:db8::1/128 dev wlan0 metric 42761"), func(args ...string) (string, error) {
		n++
		if args[0] != "-6" {
			t.Fatal(args)
		}
		if n == 1 {
			return "2001:db8::1 dev wlan0 proto static metric 42761 pref medium", nil
		}
		return "", nil
	})
	if !ok || n != 3 {
		t.Fatal(n)
	}
}
