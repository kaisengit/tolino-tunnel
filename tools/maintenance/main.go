//go:build linux

// Maintenance environment for one E80K00 build. No arbitrary commands, paths or images.
package main

import (
	"bytes"
	"fmt"
	"golang.org/x/sys/unix"
	"io"
	"os"
	"strings"
	"time"
)

const boot = "/dev/block/mmcblk0p1"
const recovery = "/dev/block/mmcblk0p2"

func read(path string, n int) []byte {
	f, e := os.Open(path)
	must(e)
	defer f.Close()
	var st unix.Stat_t
	must(unix.Fstat(int(f.Fd()), &st))
	require(st.Mode&unix.S_IFMT == unix.S_IFBLK && unix.Major(uint64(st.Rdev)) == 179, "unexpected device")
	minor := unix.Minor(uint64(st.Rdev))
	require((path == boot && minor == 1) || (path == recovery && minor == 2), "wrong partition")
	length, e := f.Seek(0, io.SeekEnd)
	must(e)
	require(length == int64(n), "wrong size")
	b := make([]byte, n)
	_, e = f.ReadAt(b, 0)
	must(e)
	return b
}
func main() {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println("STOP", e)
			os.Exit(1)
		}
	}()
	require(os.Geteuid() == 0, "no maintenance privileges")
	time.Sleep(4 * time.Second)
	mounts, e := os.ReadFile("/proc/mounts")
	must(e)
	require(!bytes.Contains(mounts, []byte("mmcblk")), "mounted partitions")
	require(digest(read(recovery, 33554432)) == recoveryHash, "recovery mismatch")
	base := read(boot, size)
	current := digest(base)
	orig, e := os.ReadFile("/stock.delta")
	must(e)
	mod, e := os.ReadFile("/tested.delta")
	must(e)
	old := replacement(base, orig, stock)
	next := replacement(base, mod, installed)
	fmt.Println("READY", current)
	for i := 0; i < 600; i++ {
		time.Sleep(time.Second)
		data, e := os.ReadFile("/dev/tolino/request")
		if e != nil {
			continue
		}
		cmd := strings.TrimSpace(string(data))
		if cmd == "" {
			continue
		}
		dest := destination(cmd, current, old, next)
		require(digest(read(boot, size)) == current, "boot changed")
		f, e := os.OpenFile(boot, os.O_RDWR|unix.O_SYNC, 0)
		must(e)
		fmt.Println("WRITING", digest(dest))
		if e = writePart(f, dest); e != nil {
			fmt.Println("write failed", e, "attempting stock restore")
			must(writePart(f, old))
			dest = old
		}
		must(f.Close())
		require(digest(read(boot, size)) == digest(dest), "verification failed")
		fmt.Println("VERIFIED", digest(dest))
		return
	}
	fmt.Println("EXPIRED")
}
