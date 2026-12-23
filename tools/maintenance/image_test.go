package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	dir := os.Getenv("TOLINO_FIXTURES")
	if dir == "" {
		t.Skip("set TOLINO_FIXTURES to the backup and tested image directory")
	}
	load := func(name string) []byte {
		b, e := os.ReadFile(filepath.Join(dir, name))
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	base := load("tolino-boot.bin")
	live := load("tolino-1610-android.img")
	if digest(base) != stock || len(base) != size {
		t.Fatal("wrong test fixture")
	}
	delta := func(b []byte) []byte { return append(bytes.Clone(b[:page]), b[offset:]...) }
	installed = digest(append(bytes.Clone(live), make([]byte, size-len(live))...))
	next := replacement(base, delta(live), installed)
	old := replacement(next, delta(base), stock)
	f, e := os.CreateTemp(t.TempDir(), "simulated-boot")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	if _, e = f.Write(base); e != nil {
		t.Fatal(e)
	}
	for _, target := range [][]byte{destination("install-verified", stock, old, next), destination("restore-stock", installed, old, next)} {
		if e = writePart(f, target); e != nil {
			t.Fatal(e)
		}
	}
	if !bytes.Equal(base, old) {
		t.Fatal("restore mismatch")
	}
}
func TestWrongDigest(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("unexpected hash accepted")
		}
	}()
	replacement(make([]byte, size), make([]byte, page+1), stock)
}
func TestRejectUnexpectedState(t *testing.T) {
	saved := installed
	defer func() { installed = saved }()
	installed = digest([]byte("candidate"))
	for _, pair := range [][2]string{{"install-verified", installed}, {"restore-stock", stock}, {"install-verified", "unknown"}, {"repair-interrupted", "unknown"}, {"restore-stock", "unknown"}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("accepted %v", pair)
				}
			}()
			destination(pair[0], pair[1], nil, nil)
		}()
	}
}
