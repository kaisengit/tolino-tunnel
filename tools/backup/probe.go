// One-shot offline test for the E80K00 RAM recovery. No peer or routes.
package main

import (
	"crypto/sha256"
	"fmt"
	"golang.org/x/sys/unix"
	"golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun"
	"io"
	"os"
	"time"
)

func backup(path, name string, size int64) error {
	src, err := os.Open(path)
	if err != nil {
		return err
	}
	defer src.Close()
	out, err := os.OpenFile("/dev/"+name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer out.Close()
	hash := sha256.New()
	if _, err = io.CopyN(io.MultiWriter(out, hash), src, size); err != nil {
		return err
	}
	fmt.Printf("%s %x\n", name, hash.Sum(nil))
	return out.Chmod(0644)
}

func test() error {
	fd, err := unix.Open("/dev/tun", unix.O_RDWR|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return fmt.Errorf("open tun: %w", err)
	}
	req, err := unix.NewIfreq("wgtest0")
	if err != nil {
		return err
	}
	req.SetUint16(unix.IFF_TUN | unix.IFF_NO_PI | unix.IFF_TUN_EXCL)
	if err = unix.IoctlIfreq(fd, unix.TUNSETIFF, req); err != nil {
		unix.Close(fd)
		return fmt.Errorf("tun ioctl: %w", err)
	}
	fmt.Println("TUN created")
	file := os.NewFile(uintptr(fd), "/dev/tun")
	defer file.Close()
	t, err := tun.CreateTUNFromFile(file, 1280)
	if err != nil {
		return fmt.Errorf("wireguard tun: %w", err)
	}
	fmt.Println("WireGuard TUN initialized")
	wg := device.NewDevice(t, conn.NewDefaultBind(), device.NewLogger(device.LogLevelError, "wg "))
	defer wg.Close()
	if err = wg.Up(); err != nil {
		return fmt.Errorf("wireguard up: %w", err)
	}
	fmt.Println("WireGuard engine up, no peers")
	return wg.Down()
}

func main() {
	fmt.Println("uid", os.Geteuid())
	if os.Geteuid() != 0 {
		return
	}
	time.Sleep(3 * time.Second)
	fmt.Println("boot copy", backup("/dev/block/mmcblk0p1", "tolino-boot.bin", 6112*1024))
	fmt.Println("recovery copy", backup("/dev/block/mmcblk0p2", "tolino-recovery.bin", 32768*1024))
	fmt.Println("test result", test())
}
