package main

import (
	"os"
	"strconv"
	"strings"
)

// KitKat keeps UID mappings in netd memory. Android can restart netd
// without restarting this service. Never clear a replacement's mappings.
type daemonID struct{ pid, started string }

func identify(pid string, stat []byte) daemonID {
	f := strings.Fields(string(stat))
	if len(f) < 22 || f[0] != pid || f[1] != "(netd)" || f[3] != "1" {
		return daemonID{}
	}
	if _, err := strconv.ParseUint(f[21], 10, 64); err != nil {
		return daemonID{}
	}
	return daemonID{pid, f[21]}
}

func netdID() daemonID {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return daemonID{}
	}
	var found daemonID
	for _, entry := range entries {
		pid := entry.Name()
		if _, err := strconv.Atoi(pid); err != nil {
			continue
		}
		dir := "/proc/" + pid
		if exe, err := os.Readlink(dir + "/exe"); err != nil || exe != "/system/bin/netd" {
			continue
		}
		stat, err := os.ReadFile(dir + "/stat")
		if err != nil || found.pid != "" {
			return daemonID{}
		}
		found = identify(pid, stat)
		if found.pid == "" {
			return daemonID{}
		}
	}
	return found
}

// The KitKat resolver stores DNS lists per interface. Leave Wi-Fi's list alone.
var previous string
var servers string
var mapped bool
var owner daemonID

// KitKat uses UID-specific DNS interfaces before the default interface.
// The primary Android user spans 0..99999. Never clear unrelated mappings.
const uidLow, uidHigh = "0", "99999"

func replaced(now daemonID) bool {
	return owner.pid != "" && now.pid != "" && owner != now
}

func restore(now daemonID, resolver func(...string) bool) bool {
	if previous == "" {
		return true
	}
	if owner.pid == "" || now.pid == "" {
		return false
	}
	if replaced(now) {
		previous, servers, mapped, owner = "", "", false, daemonID{}
		return true
	}
	if mapped {
		if !resolver("clearifaceforuidrange", uidLow, uidHigh) {
			return false
		}
		mapped = false
	}
	if !resolver("setdefaultif", previous) {
		return false
	}
	resolver("flushif", previous)
	previous = ""
	servers = ""
	owner = daemonID{}
	return true
}
