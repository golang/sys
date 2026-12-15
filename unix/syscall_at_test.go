// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build darwin || freebsd || linux || netbsd || openbsd || solaris

package unix_test

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func TestLinkat(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()
	srcDir, err := os.Open(src)
	if err != nil {
		t.Fatal(err)
	}
	defer srcDir.Close()
	dstDir, err := os.Open(dst)
	if err != nil {
		t.Fatal(err)
	}
	defer dstDir.Close()

	if err := os.WriteFile(filepath.Join(src, "file"), []byte("data"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := unix.Linkat(int(srcDir.Fd()), "file", int(dstDir.Fd()), "link", 0); err != nil {
		t.Fatalf("Linkat: %v", err)
	}
	fi1, err := os.Stat(filepath.Join(src, "file"))
	if err != nil {
		t.Fatal(err)
	}
	fi2, err := os.Stat(filepath.Join(dst, "link"))
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(fi1, fi2) {
		t.Errorf("Linkat: %s/link is not a hard link to %s/file", dst, src)
	}

	err = unix.Linkat(int(srcDir.Fd()), "file", int(dstDir.Fd()), "link", 0)
	if err != unix.EEXIST {
		t.Errorf("Linkat onto an existing name: got %v, want %v", err, unix.EEXIST)
	}
}

func TestSymlinkatReadlinkat(t *testing.T) {
	tmp := t.TempDir()
	dir, err := os.Open(tmp)
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()

	const target = "target"
	if err := unix.Symlinkat(target, int(dir.Fd()), "symlink"); err != nil {
		t.Fatalf("Symlinkat: %v", err)
	}
	got, err := os.Readlink(filepath.Join(tmp, "symlink"))
	if err != nil {
		t.Fatal(err)
	}
	if got != target {
		t.Errorf("os.Readlink after Symlinkat: got %q, want %q", got, target)
	}

	buf := make([]byte, 64)
	n, err := unix.Readlinkat(int(dir.Fd()), "symlink", buf)
	if err != nil {
		t.Fatalf("Readlinkat: %v", err)
	}
	if got := string(buf[:n]); got != target {
		t.Errorf("Readlinkat: got %q, want %q", got, target)
	}
}
