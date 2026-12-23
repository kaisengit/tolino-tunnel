package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"golang.zx2c4.com/wireguard/tun"
	"net/netip"
	"os/exec"
	"strings"
	"sync/atomic"
	"time"
)

func resolver(args ...string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	b, e := exec.CommandContext(ctx, "/system/bin/ndc", append([]string{"resolver"}, args...)...).Output()
	// ndc can exit successfully on a 4xx/5xx reply.
	return e == nil && strings.HasPrefix(strings.TrimSpace(string(b)), "200 ")
}
func restoreDNS() bool {
	if previous == "" {
		return true
	}
	return restore(netdID(), resolver)
}
func throughTunnel(a netip.Addr) bool {
	out, e := ip("route", "get", a.String())
	return e == nil && strings.Contains(" "+strings.Join(strings.Fields(out), " ")+" ", " dev "+iface+" ")
}
func selectDNS(dns []netip.Addr, dev string, endpoint netip.Addr) error {
	if len(dns) == 0 {
		return nil
	}
	if dev != "wlan0" {
		return errors.New("DNS requires Wi-Fi on wlan0")
	}
	names := []string{}
	for _, a := range dns {
		if a == endpoint {
			return errors.New("DNS and peer endpoint must be different")
		}
		if !throughTunnel(a) {
			dst := netip.PrefixFrom(a, a.BitLen()).String()
			if _, e := ip("route", "add", dst, "dev", iface); e != nil || !throughTunnel(a) {
				return fmt.Errorf("No tunnel route to DNS %s", a)
			}
		}
		names = append(names, a.String())
	}
	before := netdID()
	if before.pid == "" {
		return errors.New("Cannot identify Android DNS service")
	}
	if !resolver(append([]string{"setifdns", iface, "."}, names...)...) {
		return errors.New("Android rejected DNS servers")
	}
	if !resolver("flushif", iface) {
		return errors.New("DNS cache flush failed")
	}
	if !resolver("setifaceforuidrange", iface, uidLow, uidHigh) {
		return errors.New("Android rejected VPN DNS mapping")
	}
	previous, mapped = dev, true
	owner = before
	if after := netdID(); after != before {
		// The mapping could have landed in either process. Require a reboot.
		owner = daemonID{}
		return errors.New("Android DNS changed during setup")
	}
	if !resolver("setdefaultif", iface) {
		return errors.New("Android DNS switch failed")
	}
	if netdID() != owner {
		return errors.New("Android DNS changed during setup")
	}
	servers = strings.Join(names, ", ")
	return nil
}

var testingDNS bool
var observed atomic.Bool

type testTunnel struct{ tun.Device }

func (t *testTunnel) Read(buf [][]byte, sizes []int, offset int) (int, error) {
	n, e := t.Device.Read(buf, sizes, offset)
	for i := 0; i < n; i++ {
		p := buf[i][offset : offset+sizes[i]]
		if len(p) >= 40 && p[0] == 0x45 && p[9] == 17 && bytes.Equal(p[16:20], []byte{192, 0, 2, 53}) && p[22] == 0 && p[23] == 53 && bytes.Contains(p[40:], []byte("tolino-")) {
			observed.Store(true)
		}
	}
	return n, e
}

// Test with no peer. Only run the synthetic lookup while Wi-Fi is down.
func dnsTest() string {
	if out, e := ip("route", "show", "default"); e != nil || strings.TrimSpace(out) != "" {
		return "PASS | WireGuard only. Turn Wi-Fi off to test DNS."
	}
	if _, e := ip("addr", "add", "192.0.2.2/32", "dev", iface); e != nil {
		return "DNS test address failed"
	}
	if e := selectDNS([]netip.Addr{netip.MustParseAddr("192.0.2.53")}, "wlan0", netip.Addr{}); e != nil {
		return e.Error()
	}
	// Reproduce ConnectivityService replacing the default after a Wi-Fi event.
	// The lookup must still use the per-UID mapping.
	if !resolver("setdefaultif", "wlan0") {
		return "Cannot simulate Wi-Fi DNS reset"
	}
	observed.Store(false)
	ctx, cancel := context.WithTimeout(context.Background(), 2500*time.Millisecond)
	defer cancel()
	name := fmt.Sprintf("tolino-%d.invalid.", time.Now().UnixNano())
	// The lookup intentionally has no answer. There is no remote peer.
	exec.CommandContext(ctx, "/system/bin/ping", "-c", "1", "-W", "1", name).Run()

	if !restoreDNS() {
		return "DNS restore failed. Retry Disconnect."
	}
	if observed.Load() {
		return "PASS | Tunnel DNS survived a Wi-Fi DNS reset"
	}
	return "DNS commands accepted and reset. Lookup unconfirmed."
}
