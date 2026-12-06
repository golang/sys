// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build darwin || linux

package unix_test

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

// TestXattrFlags checks that the *setxattr functions pass XATTR_CREATE and
// XATTR_REPLACE on. FreeBSD and NetBSD ignore the flags.
func TestXattrFlags(t *testing.T) {
	path := filepath.Join(t.TempDir(), "TestXattrFlags")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	fd := int(file.Fd())

	tests := []struct {
		name string
		set  func(attr string, data []byte, flags int) error
	}{
		{"Setxattr", func(attr string, data []byte, flags int) error {
			return unix.Setxattr(path, attr, data, flags)
		}},
		{"Lsetxattr", func(attr string, data []byte, flags int) error {
			return unix.Lsetxattr(path, attr, data, flags)
		}},
		{"Fsetxattr", func(attr string, data []byte, flags int) error {
			return unix.Fsetxattr(fd, attr, data, flags)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attr := "user.test" + tt.name

			err := tt.set(attr, []byte("a"), unix.XATTR_REPLACE)
			if err == unix.ENOTSUP || err == unix.EOPNOTSUPP {
				t.Skip("filesystem does not support extended attributes, skipping test")
			}
			if err == nil {
				t.Errorf("%s with XATTR_REPLACE succeeded for a missing attribute", tt.name)
				if err := unix.Removexattr(path, attr); err != nil {
					t.Fatalf("Removexattr: %v", err)
				}
			}

			if err := tt.set(attr, []byte("b"), unix.XATTR_CREATE); err != nil {
				t.Fatalf("%s with XATTR_CREATE: %v", tt.name, err)
			}
			if err := tt.set(attr, []byte("c"), unix.XATTR_CREATE); err != unix.EEXIST {
				t.Errorf("%s with XATTR_CREATE for an existing attribute: got %v, want %v", tt.name, err, unix.EEXIST)
			}
			if err := tt.set(attr, []byte("d"), unix.XATTR_REPLACE); err != nil {
				t.Fatalf("%s with XATTR_REPLACE: %v", tt.name, err)
			}

			buf := make([]byte, 16)
			n, err := unix.Getxattr(path, attr, buf)
			if err != nil {
				t.Fatalf("Getxattr: %v", err)
			}
			if got := string(buf[:n]); got != "d" {
				t.Errorf("Getxattr: got %q, want %q", got, "d")
			}

			if err := unix.Removexattr(path, attr); err != nil {
				t.Fatalf("Removexattr: %v", err)
			}
		})
	}
}
