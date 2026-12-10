// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package unix_test

import (
	"bytes"
	"encoding/binary"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

var testData = []byte("This is a test\n")

// stringsFromByteSlice converts a sequence of attributes to a []string.
// On Darwin, each entry is a NULL-terminated string.
func stringsFromByteSlice(buf []byte) []string {
	var result []string
	off := 0
	for i, b := range buf {
		if b == 0 {
			result = append(result, string(buf[off:i]))
			off = i + 1
		}
	}
	return result
}

func createTestFile(t *testing.T) string {
	filename := filepath.Join(t.TempDir(), t.Name())
	err := os.WriteFile(filename, testData, 0600)
	if err != nil {
		t.Fatal(err)
	}
	return filename
}

func TestClonefile(t *testing.T) {
	fileName := createTestFile(t)

	clonedName := fileName + "-cloned"
	err := unix.Clonefile(fileName, clonedName, 0)
	if err == unix.ENOSYS || err == unix.ENOTSUP {
		t.Skip("clonefile is not available or supported, skipping test")
	} else if err != nil {
		t.Fatal(err)
	}

	clonedData, err := os.ReadFile(clonedName)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(testData, clonedData) {
		t.Errorf("Clonefile: got %q, expected %q", clonedData, testData)
	}
}

func TestClonefileatWithCwd(t *testing.T) {
	fileName := createTestFile(t)

	clonedName := fileName + "-cloned"
	err := unix.Clonefileat(unix.AT_FDCWD, fileName, unix.AT_FDCWD, clonedName, 0)
	if err == unix.ENOSYS || err == unix.ENOTSUP {
		t.Skip("clonefileat is not available or supported, skipping test")
	} else if err != nil {
		t.Fatal(err)
	}

	clonedData, err := os.ReadFile(clonedName)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(testData, clonedData) {
		t.Errorf("Clonefileat: got %q, expected %q", clonedData, testData)
	}
}

func TestClonefileatWithRelativePaths(t *testing.T) {
	srcFileName := createTestFile(t)
	srcDir := filepath.Dir(srcFileName)
	srcFd, err := unix.Open(srcDir, unix.O_RDONLY|unix.O_DIRECTORY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(srcFd)

	dstDir := t.TempDir()
	dstFd, err := unix.Open(dstDir, unix.O_RDONLY|unix.O_DIRECTORY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(dstFd)

	dstFile, err := os.Create(filepath.Join(dstDir, "TestClonefileat"))
	if err != nil {
		t.Fatal(err)
	}
	err = os.Remove(dstFile.Name())
	if err != nil {
		t.Fatal(err)
	}

	src := filepath.Base(srcFileName)
	dst := filepath.Base(dstFile.Name())
	err = unix.Clonefileat(srcFd, src, dstFd, dst, 0)
	if err == unix.ENOSYS || err == unix.ENOTSUP {
		t.Skip("clonefileat is not available or supported, skipping test")
	} else if err != nil {
		t.Fatal(err)
	}

	clonedData, err := os.ReadFile(dstFile.Name())
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(testData, clonedData) {
		t.Errorf("Clonefileat: got %q, expected %q", clonedData, testData)
	}
}

func TestFclonefileat(t *testing.T) {
	fileName := createTestFile(t)
	dir := filepath.Dir(fileName)

	fd, err := unix.Open(fileName, unix.O_RDONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(fd)

	dstFile, err := os.Create(filepath.Join(dir, "dst"))
	if err != nil {
		t.Fatal(err)
	}
	os.Remove(dstFile.Name())

	err = unix.Fclonefileat(fd, unix.AT_FDCWD, dstFile.Name(), 0)
	if err == unix.ENOSYS || err == unix.ENOTSUP {
		t.Skip("clonefileat is not available or supported, skipping test")
	} else if err != nil {
		t.Fatal(err)
	}

	clonedData, err := os.ReadFile(dstFile.Name())
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(testData, clonedData) {
		t.Errorf("Fclonefileat: got %q, expected %q", clonedData, testData)
	}
}

func TestFcntlFstore(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), t.Name())
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	fstore := &unix.Fstore_t{
		Flags:   unix.F_ALLOCATEALL,
		Posmode: unix.F_PEOFPOSMODE,
		Offset:  0,
		Length:  1 << 10,
	}
	err = unix.FcntlFstore(f.Fd(), unix.F_PREALLOCATE, fstore)
	if err == unix.EOPNOTSUPP {
		t.Skipf("fcntl with F_PREALLOCATE not supported, skipping test")
	} else if err != nil {
		t.Fatalf("FcntlFstore: %v", err)
	}

	st, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}

	if st.Size() != 0 {
		t.Errorf("FcntlFstore: got size = %d, want %d", st.Size(), 0)
	}

}

func TestGetsockoptXucred(t *testing.T) {
	fds, err := unix.Socketpair(unix.AF_LOCAL, unix.SOCK_STREAM, 0)
	if err != nil {
		t.Fatalf("Socketpair: %v", err)
	}

	srvFile := os.NewFile(uintptr(fds[0]), "server")
	cliFile := os.NewFile(uintptr(fds[1]), "client")
	defer srvFile.Close()
	defer cliFile.Close()

	srv, err := net.FileConn(srvFile)
	if err != nil {
		t.Fatalf("FileConn: %v", err)
	}
	defer srv.Close()

	cli, err := net.FileConn(cliFile)
	if err != nil {
		t.Fatalf("FileConn: %v", err)
	}
	defer cli.Close()

	cred, err := unix.GetsockoptXucred(fds[1], unix.SOL_LOCAL, unix.LOCAL_PEERCRED)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("got: %+v", cred)
	if got, want := cred.Uid, os.Getuid(); int(got) != int(want) {
		t.Errorf("uid = %v; want %v", got, want)
	}
	if cred.Ngroups > 0 {
		if got, want := cred.Groups[0], os.Getgid(); int(got) != int(want) {
			t.Errorf("gid = %v; want %v", got, want)
		}
	}
}

func TestSysctlKinfoProc(t *testing.T) {
	pid := unix.Getpid()
	kp, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil {
		t.Fatalf("SysctlKinfoProc: %v", err)
	}
	if got, want := int(kp.Proc.P_pid), pid; got != want {
		t.Errorf("got pid %d, want %d", got, want)
	}
}

func TestSysctlKinfoProcSlice(t *testing.T) {
	kps, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		t.Fatalf("SysctlKinfoProc: %v", err)
	}
	if len(kps) == 0 {
		t.Errorf("SysctlKinfoProcSlice: expected at least one process")
	}

	uid := unix.Getuid()
	kps, err = unix.SysctlKinfoProcSlice("kern.proc.uid", uid)
	if err != nil {
		t.Fatalf("SysctlKinfoProc: %v", err)
	}
	if len(kps) == 0 {
		t.Errorf("SysctlKinfoProcSlice: expected at least one process")
	}

	for _, kp := range kps {
		if got, want := int(kp.Eproc.Ucred.Uid), uid; got != want {
			t.Errorf("process %d: got uid %d, want %d", kp.Proc.P_pid, got, want)
		}
	}
}

func TestGetattrlist(t *testing.T) {
	fileName := createTestFile(t)

	var st unix.Stat_t
	if err := unix.Stat(fileName, &st); err != nil {
		t.Fatalf("Stat: %v", err)
	}

	fd, err := unix.Open(fileName, unix.O_RDONLY, 0)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer unix.Close(fd)

	calls := []struct {
		name string
		fn   func(*unix.Attrlist, []byte) error
	}{
		{
			name: "Getattrlist",
			fn: func(al *unix.Attrlist, buf []byte) error {
				return unix.Getattrlist(fileName, al, buf, unix.FSOPT_NOFOLLOW)
			},
		},
		{
			name: "Fgetattrlist",
			fn: func(al *unix.Attrlist, buf []byte) error {
				return unix.Fgetattrlist(fd, al, buf, 0)
			},
		},
	}

	// Verify basic attribute retrieval (ATTR_CMN_FILEID).
	for _, tc := range calls {
		al := unix.Attrlist{
			Bitmapcount: unix.ATTR_BIT_MAP_COUNT,
			Commonattr:  unix.ATTR_CMN_RETURNED_ATTRS | unix.ATTR_CMN_FILEID,
		}
		buf := make([]byte, 64)
		if err := tc.fn(&al, buf); err != nil {
			t.Fatalf("%s(FILEID): %v", tc.name, err)
		}
		totalLen := binary.NativeEndian.Uint32(buf[0:4])
		if totalLen < 32 {
			t.Fatalf("%s(FILEID): length = %d, want >= 32", tc.name, totalLen)
		}
		returnedCommon := binary.NativeEndian.Uint32(buf[4:8])
		if returnedCommon&unix.ATTR_CMN_RETURNED_ATTRS == 0 {
			t.Fatalf("%s(FILEID): ATTR_CMN_RETURNED_ATTRS not set in returned mask %#x", tc.name, returnedCommon)
		}
		if returnedCommon&unix.ATTR_CMN_FILEID == 0 {
			t.Fatalf("%s(FILEID): ATTR_CMN_FILEID not set in returned mask %#x", tc.name, returnedCommon)
		}
		gotIno := binary.NativeEndian.Uint64(buf[24:32])
		if gotIno != st.Ino {
			t.Errorf("%s(FILEID): got inode %d, want %d", tc.name, gotIno, st.Ino)
		}
	}

	// A freshly created file with no ACL should have ATTR_CMN_EXTENDED_SECURITY clear.
	for _, tc := range calls {
		al := unix.Attrlist{
			Bitmapcount: unix.ATTR_BIT_MAP_COUNT,
			Commonattr:  unix.ATTR_CMN_RETURNED_ATTRS | unix.ATTR_CMN_EXTENDED_SECURITY,
		}
		buf := make([]byte, 4096)
		if err := tc.fn(&al, buf); err != nil {
			t.Fatalf("%s(no ACL): %v", tc.name, err)
		}
		totalLen := binary.NativeEndian.Uint32(buf[0:4])
		if totalLen < 24 {
			t.Fatalf("%s(no ACL): length = %d, want >= 24", tc.name, totalLen)
		}
		returnedCommon := binary.NativeEndian.Uint32(buf[4:8])
		if returnedCommon&unix.ATTR_CMN_RETURNED_ATTRS == 0 {
			t.Fatalf("%s(no ACL): ATTR_CMN_RETURNED_ATTRS not set in returned mask %#x", tc.name, returnedCommon)
		}
		if returnedCommon&unix.ATTR_CMN_EXTENDED_SECURITY != 0 {
			t.Errorf("%s(no ACL): ATTR_CMN_EXTENDED_SECURITY unexpectedly set in %#x", tc.name, returnedCommon)
		}
	}

	if runtime.GOOS == "ios" {
		t.Skip("chmod +a is not available on ios")
	}

	out, err := exec.Command("chmod", "+a", "staff allow write", fileName).CombinedOutput()
	if err != nil {
		if strings.Contains(string(out), "Operation not supported") || strings.Contains(string(out), "not supported") {
			t.Skipf("filesystem does not support ACLs: %s", out)
		}
		t.Fatalf("chmod +a failed: %v: %s", err, out)
	}

	// After adding an ACL entry, ATTR_CMN_EXTENDED_SECURITY should be set and
	// return a kauth_filesec with one permit ACE granting KAUTH_VNODE_WRITE_DATA.
	for _, tc := range calls {
		al := unix.Attrlist{
			Bitmapcount: unix.ATTR_BIT_MAP_COUNT,
			Commonattr:  unix.ATTR_CMN_RETURNED_ATTRS | unix.ATTR_CMN_EXTENDED_SECURITY,
		}
		buf := make([]byte, 4096)
		if err := tc.fn(&al, buf); err != nil {
			t.Fatalf("%s(ACL): %v", tc.name, err)
		}
		totalLen := binary.NativeEndian.Uint32(buf[0:4])
		if totalLen < 32 || int(totalLen) > len(buf) {
			t.Fatalf("%s(ACL): unexpected length = %d (buf len %d)", tc.name, totalLen, len(buf))
		}
		returnedCommon := binary.NativeEndian.Uint32(buf[4:8])
		if returnedCommon&unix.ATTR_CMN_EXTENDED_SECURITY == 0 {
			t.Fatalf("%s(ACL): ATTR_CMN_EXTENDED_SECURITY not set in returned mask %#x", tc.name, returnedCommon)
		}

		// attrreference_t starts at offset 24 (after 4-byte length and 20-byte attribute_set_t).
		const attrRefOff = 24
		dataOffset := int32(binary.NativeEndian.Uint32(buf[attrRefOff : attrRefOff+4]))
		dataLen := binary.NativeEndian.Uint32(buf[attrRefOff+4 : attrRefOff+8])
		dataStart := attrRefOff + int(dataOffset)
		if dataStart < attrRefOff+8 || dataStart+int(dataLen) > int(totalLen) {
			t.Fatalf("%s(ACL): invalid attrreference offset=%d len=%d (total=%d)", tc.name, dataOffset, dataLen, totalLen)
		}

		// struct kauth_filesec header is 44 bytes:
		// fsec_magic (4) + fsec_owner (16) + fsec_group (16) + acl_entrycount (4) + acl_flags (4).
		// Each struct kauth_ace is 24 bytes: ace_applicable (16) + ace_flags (4) + ace_rights (4).
		const (
			filesecHdrSize = 44
			aceSize        = 24
		)
		if dataLen < filesecHdrSize+aceSize {
			t.Fatalf("%s(ACL): filesec length = %d, want >= %d", tc.name, dataLen, filesecHdrSize+aceSize)
		}
		fsec := buf[dataStart : dataStart+int(dataLen)]

		magic := binary.NativeEndian.Uint32(fsec[0:4])
		if magic != unix.KAUTH_FILESEC_MAGIC {
			t.Errorf("%s(ACL): fsec_magic = %#x, want %#x", tc.name, magic, unix.KAUTH_FILESEC_MAGIC)
		}
		entryCount := binary.NativeEndian.Uint32(fsec[36:40])
		if entryCount == unix.KAUTH_FILESEC_NOACL || entryCount != 1 {
			t.Fatalf("%s(ACL): acl_entrycount = %#x, want 1", tc.name, entryCount)
		}

		ace := fsec[filesecHdrSize : filesecHdrSize+aceSize]
		aceFlags := binary.NativeEndian.Uint32(ace[16:20])
		aceRights := binary.NativeEndian.Uint32(ace[20:24])
		if got := aceFlags & unix.KAUTH_ACE_KINDMASK; got != unix.KAUTH_ACE_PERMIT {
			t.Errorf("%s(ACL): ace kind = %#x, want KAUTH_ACE_PERMIT (%#x)", tc.name, got, unix.KAUTH_ACE_PERMIT)
		}
		if aceFlags&unix.KAUTH_ACE_INHERITED != 0 {
			t.Errorf("%s(ACL): KAUTH_ACE_INHERITED unexpectedly set in %#x", tc.name, aceFlags)
		}
		if aceFlags&unix.KAUTH_ACE_ONLY_INHERIT != 0 {
			t.Errorf("%s(ACL): KAUTH_ACE_ONLY_INHERIT unexpectedly set in %#x", tc.name, aceFlags)
		}
		if aceRights&unix.KAUTH_VNODE_WRITE_DATA == 0 {
			t.Errorf("%s(ACL): ace rights = %#x, want KAUTH_VNODE_WRITE_DATA (%#x) set", tc.name, aceRights, unix.KAUTH_VNODE_WRITE_DATA)
		}
	}
}
