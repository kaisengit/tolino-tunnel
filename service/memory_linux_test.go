package main

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"fmt"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"

	"golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun/tuntest"
)

func sampleMemory(t *testing.T, phase string) {
	time.Sleep(250 * time.Millisecond)
	data, err := os.ReadFile("/proc/self/status")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "VmRSS:") || strings.HasPrefix(line, "VmHWM:") {
			t.Logf("batch=%d %s %s", conn.IdealBatchSize, phase, line)
		}
	}
}

func testEngine(t *testing.T) (*device.Device, *tuntest.ChannelTUN) {
	c := tuntest.NewChannelTUN()
	d := device.NewDevice(c.TUN(), conn.NewDefaultBind(), device.NewLogger(device.LogLevelSilent, ""))
	if e := d.Up(); e != nil {
		d.Close()
		t.Fatal(e)
	}
	return d, c
}

// Compare each binary in its own unprivileged process. No system TUN,
// routes, DNS, saved profile or external peer is involved.
func TestEngineMemory(t *testing.T) {
	sampleMemory(t, "initial")
	for i := 0; i < 3; i++ {
		wg, _ = testEngine(t)
		sampleMemory(t, "up")
		if conn.IdealBatchSize == 128 {
			closeEngine()
		} else {
			stop()
		}
		sampleMemory(t, "down")
	}
}

func TestLoopback(t *testing.T) {
	a, x := testEngine(t)
	defer a.Close()
	b, y := testEngine(t)
	defer b.Close()
	key := func() *ecdh.PrivateKey {
		k, e := ecdh.X25519().GenerateKey(rand.Reader)
		if e != nil {
			t.Fatal(e)
		}
		return k
	}
	ka, kb := key(), key()
	config := func(d, other *device.Device, priv, peer *ecdh.PrivateKey, ip string) {
		settings, e := other.IpcGet()
		if e != nil {
			t.Fatal(e)
		}
		_, tail, ok := strings.Cut(settings, "listen_port=")
		port, _, _ := strings.Cut(tail, "\n")
		if !ok || port == "0" {
			t.Fatal("missing bound port")
		}
		if e = d.IpcSet(fmt.Sprintf("private_key=%x\npublic_key=%x\nendpoint=127.0.0.1:%s\nallowed_ip=%s/32\n", priv.Bytes(), peer.PublicKey().Bytes(), port, ip)); e != nil {
			t.Fatal("peer setup failed")
		}
	}
	config(a, b, ka, kb, "192.0.2.2")
	config(b, a, kb, ka, "192.0.2.1")
	p, q := netip.MustParseAddr("192.0.2.1"), netip.MustParseAddr("192.0.2.2")
	deadline := time.After(20 * time.Second)
	for i := 0; i < 128; i++ {
		packet := tuntest.Ping(q, p)
		if i%2 == 1 {
			packet = append(packet, make([]byte, 1420-len(packet))...)
			packet[2], packet[3] = 5, 140
		}
		select {
		case x.Outbound <- packet:
		case <-deadline:
			t.Fatal("send timeout")
		}
		select {
		case got := <-y.Inbound:
			if !bytes.Equal(got, packet) {
				t.Fatal("payload mismatch")
			}
		case <-deadline:
			t.Fatal("receive timeout")
		}
		x, y = y, x
		p, q = q, p
	}
	sampleMemory(t, "two peers")
}
