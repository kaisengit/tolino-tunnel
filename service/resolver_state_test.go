package main

import (
	"strings"
	"testing"
)

func TestResolverIdentity(t *testing.T) {
	stat := "3137 (netd) S 1 " + strings.Repeat("0 ", 17) + "21081 0"
	if identify("3137", []byte(stat)) != (daemonID{"3137", "21081"}) {
		t.Fatal("wrong process identity")
	}
	for _, bad := range []string{"", strings.Replace(stat, "netd", "other", 1), strings.Replace(stat, " S 1 ", " S 2 ", 1), strings.Replace(stat, "21081", "bad", 1)} {
		if identify("3137", []byte(bad)).pid != "" {
			t.Fatal("accepted malformed or unrelated process")
		}
	}
}

func TestResolverRestore(t *testing.T) {
	old := daemonID{"3137", "21081"}
	reset := func() { previous, servers, mapped, owner = "wlan0", "192.0.2.53", true, old }
	defer func() { previous, servers, mapped, owner = "", "", false, daemonID{} }()
	unexpected := func(...string) bool { t.Fatal("unexpected resolver change"); return false }
	for _, next := range []daemonID{{"3138", "21091"}, {"3137", "21091"}} {
		reset()
		if !restore(next, unexpected) || mapped || previous != "" || servers != "" || owner.pid != "" {
			t.Fatal("stale state")
		}
	}
	reset()
	if restore(daemonID{}, unexpected) || !mapped {
		t.Fatal("missing process is not proof of restart")
	}
	if restore(old, func(...string) bool { return false }) || !mapped {
		t.Fatal("lost pending cleanup")
	}
	var calls []string
	run := func(args ...string) bool { calls = append(calls, strings.Join(args, " ")); return len(calls) != 2 }
	if restore(old, run) || mapped || previous == "" {
		t.Fatal("default restore should remain pending")
	}
	if !restore(old, run) || previous != "" || strings.Join(calls, ",") != "clearifaceforuidrange 0 99999,setdefaultif wlan0,setdefaultif wlan0,flushif wlan0" {
		t.Fatal(calls)
	}
	if !restore(old, unexpected) {
		t.Fatal("repeated disconnect")
	}
	reset()
	owner = daemonID{}
	if restore(old, unexpected) {
		t.Fatal("ambiguous owner")
	}
}
