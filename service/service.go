package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"golang.org/x/sys/unix"
	"golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun"
	"io"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"runtime/debug"
	"strconv"
	"strings"
	"time"
)

const iface = "wgtolino"
const socket = "/dev/socket/tolinowg"
const app = "/data/data/local.tolino.tunnel"

var expectedUID string
var wg *device.Device
var bypass []string

func ip(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	b, e := exec.CommandContext(ctx, "/system/bin/ip", args...).Output()
	return string(b), e
}
func stop() {
	restoreDNS()
	if wg != nil {
		closeEngine()
		// Run only on real shutdown. The command loop serializes reconnects.
		debug.FreeOSMemory()
	}
	if len(bypass) > 0 && clearEndpoint(bypass, ip) {
		bypass = nil
	}
}
func closeEngine() {
	wg.Close()
	wg = nil
}
func create(mtu int) error {
	fd, e := unix.Open("/dev/tun", unix.O_RDWR|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if e != nil {
		return errors.New("TUN unavailable")
	}
	req, _ := unix.NewIfreq(iface)
	req.SetUint16(unix.IFF_TUN | unix.IFF_NO_PI | unix.IFF_TUN_EXCL)
	if unix.IoctlIfreq(fd, unix.TUNSETIFF, req) != nil {
		unix.Close(fd)
		return errors.New("Cannot create tunnel")
	}
	file := os.NewFile(uintptr(fd), "/dev/tun")
	t, e := tun.CreateTUNFromFile(file, mtu)
	if e != nil {
		file.Close()
		return errors.New("TUN setup failed")
	}
	var tunnel tun.Device = t
	if testingDNS {
		tunnel = &testTunnel{Device: t}
	}
	wg = device.NewDevice(tunnel, conn.NewDefaultBind(), device.NewLogger(device.LogLevelSilent, ""))
	return nil
}
func start(c config, endpoint string) (err error) {
	addr, e := netip.ParseAddr(endpoint)
	if e != nil || addr.Zone() != "" || addr.IsLoopback() || !addr.IsGlobalUnicast() {
		return errors.New("Invalid endpoint IP")
	}
	route, e := ip("route", "get", addr.String())
	if e != nil {
		return errors.New("Connect to Wi-Fi first")
	}
	words := strings.Fields(route)
	dev, gw := "", ""
	for i := 0; i+1 < len(words); i++ {
		switch words[i] {
		case "dev":
			dev = words[i+1]
		case "via":
			gw = words[i+1]
		}
	}
	if dev == "" || dev == iface || dev == "lo" {
		return errors.New("No route to endpoint")
	}
	if err = create(c.mtu); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			stop()
		}
	}()
	for _, p := range c.routes {
		if p.Contains(addr) {
			args := []string{addr.String() + "/" + strconv.Itoa(addr.BitLen())}
			if gw != "" {
				args = append(args, "via", gw)
			}
			args = append(args, "dev", dev, "metric", "42761")
			if _, e = ip(append([]string{"route", "add"}, args...)...); e != nil {
				return errors.New("Cannot preserve endpoint route")
			}
			bypass = args
			break
		}
	}
	if wg.IpcSet(c.settings+"endpoint="+net.JoinHostPort(addr.String(), c.port)+"\n") != nil {
		return errors.New("WireGuard rejected the profile")
	}
	for _, p := range c.addresses {
		// Host masks keep automatic connected routes within AllowedIPs.
		if _, e = ip("addr", "add", p.Addr().String()+"/"+strconv.Itoa(p.Addr().BitLen()), "dev", iface); e != nil {
			return errors.New("Address setup failed")
		}
	}
	if _, e = ip("link", "set", "dev", iface, "up"); e != nil {
		return errors.New("Interface setup failed")
	}
	if wg.Up() != nil {
		return errors.New("UDP bind failed")
	}
	for _, p := range c.routes {
		targets := []string{p.String()}
		if p.Bits() == 0 {
			if p.Addr().Is4() {
				targets = []string{"0.0.0.0/1", "128.0.0.0/1"}
			} else {
				targets = []string{"::/1", "8000::/1"}
			}
		}
		for _, dst := range targets {
			if _, e = ip("route", "add", dst, "dev", iface); e != nil {
				return errors.New("Route conflict or unsupported address family")
			}
		}
	}
	return selectDNS(c.dns, dev, addr)
}
func status() string {
	if wg == nil {
		if previous != "" {
			return "ON | DNS restore pending. Tap Disconnect."
		}
		if len(bypass) > 0 {
			return "ON | Route cleanup pending. Tap Disconnect."
		}
		return "OFF"
	}
	if previous != "" && replaced(netdID()) {
		return "ON | DNS reset. Disconnect and reconnect."
	}
	suffix := ""
	if servers != "" {
		suffix = " | DNS " + servers
	}
	data, e := wg.IpcGet()
	if e != nil {
		return "ON | Status unavailable"
	}
	for _, line := range strings.Split(data, "\n") {
		if s, ok := strings.CutPrefix(line, "last_handshake_time_sec="); ok {
			n, _ := strconv.ParseInt(s, 10, 64)
			if n > 0 {
				return "ON | Last handshake " + time.Since(time.Unix(n, 0)).Round(time.Second).String() + " ago" + suffix
			}
		}
	}
	return "ON | No handshake yet" + suffix
}
func command(msg string) string {
	cmd, rest, _ := strings.Cut(msg, "\n")
	switch cmd {
	case "version":
		return "2"
	case "status":
		return status()
	case "stop":
		stop()
		return status()
	case "test":
		if wg != nil || previous != "" || len(bypass) != 0 {
			return "Disconnect first"
		}
		testingDNS = true
		defer func() { testingDNS = false }()
		if err := create(1280); err != nil {
			return err.Error()
		}
		defer stop()
		if _, err := ip("link", "set", "dev", iface, "up"); err != nil {
			return "Link test failed"
		}
		if wg.Up() != nil {
			return "UDP test failed"
		}
		return dnsTest()
	case "check", "start":
		if wg != nil || previous != "" || len(bypass) != 0 {
			return "Disconnect first"
		}
		endpoint, raw, _ := strings.Cut(rest, "\n")
		c, e := parse(raw)
		if e != nil {
			return e.Error()
		}
		if cmd == "check" {
			if len(c.dns) > 0 {
				return fmt.Sprint("OK DNS ", c.dns)
			}
			return "OK"
		}
		if e = start(c, endpoint); e != nil {
			return e.Error()
		}
		return status()
	}
	return "Unknown command"
}
func handle(c *net.UnixConn, uid uint32) {
	defer c.Close()
	c.SetDeadline(time.Now().Add(10 * time.Second))
	raw, e := c.SyscallConn()
	if e != nil {
		return
	}
	var cred *unix.Ucred
	raw.Control(func(fd uintptr) { cred, _ = unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED) })
	var st unix.Stat_t
	if cred == nil || cred.Uid != uid || unix.Lstat(app, &st) != nil || st.Uid != uid || st.Mode&unix.S_IFMT != unix.S_IFDIR {
		return
	}
	r := bufio.NewReader(io.LimitReader(c, 33000))
	line, e := r.ReadString('\n')
	if e != nil {
		return
	}
	n, e := strconv.Atoi(strings.TrimSpace(line))
	if e != nil || n <= 0 || n > 32800 {
		return
	}
	b := make([]byte, n)
	if _, e = io.ReadFull(r, b); e != nil {
		return
	}
	fmt.Fprintln(c, command(string(b)))
}
func main() {
	id, e := strconv.Atoi(expectedUID)
	if e != nil || id < 10000 || id > 19999 || os.Geteuid() != 0 {
		return
	}
	unix.Umask(0077)
	os.Remove(socket)
	l, e := net.ListenUnix("unix", &net.UnixAddr{Name: socket, Net: "unix"})
	if e != nil {
		return
	}
	defer l.Close()
	defer stop()
	if os.Chown(socket, id, -1) != nil || os.Chmod(socket, 0600) != nil {
		return
	}
	for {
		c, e := l.AcceptUnix()
		if e != nil {
			return
		}
		handle(c, uint32(id))
	}
}
