package main

import (
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"
)

func demo() string {
	key := func() string {
		b := make([]byte, 32)
		if _, e := rand.Read(b); e != nil {
			panic(e)
		}
		return base64.StdEncoding.EncodeToString(b)
	}
	return "[Interface]\r\nAddress=10.4.0.2/24,fd00::2/64\nPrivateKey=" + key() + "\nDNS=10.4.0.1\n[Peer]\nPublicKey=" + key() + "\nPresharedKey=" + key() + "\nEndpoint=example.org:51820\nAllowedIPs=0.0.0.0/0, ::/0\nPersistentKeepalive=25\n"
}
func TestProfile(t *testing.T) {
	c, e := parse(demo())
	if e != nil || len(c.routes) != 2 || len(c.addresses) != 2 || len(c.dns) != 1 || !strings.Contains(c.settings, "persistent_keepalive_interval=25") {
		t.Fatal("valid profile rejected")
	}
	for _, extra := range []string{"PostUp=echo test", "[Peer]", "AllowedIPs=bad", "Endpoint=more:99999", "ListenPort=123", "PublicKey=foo"} {
		if _, e := parse(demo() + extra); e == nil {
			t.Error(extra)
		}
	}
}
func TestDNS(t *testing.T) {
	raw := strings.Replace(demo(), "10.4.0.1", "192.0.2.53", 1)
	for _, route := range []string{"0.0.0.0/0", "192.0.2.0/24", "192.0.2.53/32"} {
		c, e := parse(strings.Replace(raw, "0.0.0.0/0", route, 1))
		if e != nil || len(c.dns) != 1 || c.dns[0].String() != "192.0.2.53" {
			t.Fatal(route, e)
		}
	}
	for _, bad := range []string{strings.Replace(raw, "0.0.0.0/0", "10.0.0.0/8", 1), strings.Replace(raw, "192.0.2.53", "localhost", 1)} {
		if _, e := parse(bad); e == nil {
			t.Error("expected rejected DNS")
		}
	}
}
