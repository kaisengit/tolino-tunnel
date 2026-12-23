package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
)

const size = 6258688
const page = 2048
const offset = 4026368
const stock = "b20fe641bb312665e5e2e8fb99f97ca667dae286dc46dfb13e441207c63495f4"

// Padded partition digest fixed at build time after the temporary boot.
var installed string

const recoveryHash = "bd69462a3ab63422fab0fa55f702d916abddc448a345f031bd8fa28543904560"

func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func must(err error) {
	if err != nil {
		panic(err)
	}
}
func require(ok bool, msg string) {
	if !ok {
		panic(msg)
	}
}
func destination(cmd, current string, original, tested []byte) []byte {
	require(len(installed) == 64 && installed != stock, "invalid target")
	switch {
	case cmd == "install-verified" && current == stock:
		return tested
	case cmd == "restore-stock" && current == installed:
		return original
	default:
		panic("request does not match the boot partition")
	}
}
func replacement(base, delta []byte, want string) []byte {
	require(len(base) == size && len(delta) > page && len(delta) <= page+size-offset, "wrong image size")
	b := make([]byte, size)
	copy(b, delta[:page])
	copy(b[page:offset], base[page:offset])
	copy(b[offset:], delta[page:])
	require(digest(b) == want, "payload check failed")
	return b
}
func writePart(f *os.File, b []byte) error {
	// Leave the entire kernel region alone and commit the header last.
	if _, e := f.WriteAt(b[offset:], offset); e != nil {
		return e
	}
	if e := f.Sync(); e != nil {
		return e
	}
	if _, e := f.WriteAt(b[:page], 0); e != nil {
		return e
	}
	if e := f.Sync(); e != nil {
		return e
	}
	reread := make([]byte, size)
	if _, e := f.ReadAt(reread, 0); e != nil {
		return e
	}
	if !bytes.Equal(b, reread) {
		return fmt.Errorf("readback mismatch")
	}
	return nil
}
