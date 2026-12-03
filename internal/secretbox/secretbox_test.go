package secretbox

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestSealOpenRoundTrip(t *testing.T) {
	b, err := LoadOrCreate(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range []string{"", "hunter2", "päss wörd ✓", strings.Repeat("x", 4096)} {
		s, err := b.Seal(in)
		if err != nil {
			t.Fatal(err)
		}
		got, err := b.Open(s)
		if err != nil || got != in {
			t.Fatalf("round trip of %q: got %q, %v", in, got, err)
		}
	}
}

// A fresh nonce per Seal: equal plaintexts must not give equal ciphertexts,
// otherwise a leaked database reveals which devices share a password.
func TestSealIsRandomised(t *testing.T) {
	b, _ := LoadOrCreate(t.TempDir())
	a, _ := b.Seal("same")
	c, _ := b.Seal("same")
	if a == c {
		t.Fatal("two seals of the same plaintext are identical")
	}
	if strings.Contains(a, "same") {
		t.Fatal("ciphertext contains plaintext")
	}
}

// GCM authenticates: a flipped byte or a different key must fail loudly
// instead of returning garbage as a password.
func TestOpenRejectsTamperedAndForeignData(t *testing.T) {
	dir := t.TempDir()
	b, _ := LoadOrCreate(dir)
	s, _ := b.Seal("secret")
	flipped := []byte(s)
	if flipped[len(flipped)/2] == 'A' {
		flipped[len(flipped)/2] = 'B'
	} else {
		flipped[len(flipped)/2] = 'A'
	}
	for name, in := range map[string]string{"tampered": string(flipped), "not base64": "%%%", "too short": "QUJD", "empty": ""} {
		if _, err := b.Open(in); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
	other, _ := LoadOrCreate(t.TempDir())
	if _, err := other.Open(s); err == nil {
		t.Error("opened with a different key")
	}
}

// The key must survive a restart, or every stored password becomes unreadable.
func TestLoadOrCreateIsStableAndPrivate(t *testing.T) {
	dir := t.TempDir()
	b1, err := LoadOrCreate(dir)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := b1.Seal("pw")
	b2, err := LoadOrCreate(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := b2.Open(s); err != nil || got != "pw" {
		t.Fatalf("second load cannot open: %q %v", got, err)
	}
	fi, err := os.Stat(filepath.Join(dir, "secret.key"))
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 || fi.Size() != 32 {
		t.Fatalf("key file mode %v size %d", fi.Mode().Perm(), fi.Size())
	}
}

// A damaged or world-readable key must stop startup: silently creating a new
// key would orphan stored passwords, and a loose mode defeats the box.
func TestLoadRefusesBadKeyFile(t *testing.T) {
	for name, tc := range map[string]struct {
		data []byte
		mode os.FileMode
	}{
		"short":          {make([]byte, 16), 0o600},
		"long":           {make([]byte, 64), 0o600},
		"group readable": {make([]byte, 32), 0o640},
		"world readable": {make([]byte, 32), 0o644},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			p := filepath.Join(dir, "secret.key")
			if err := os.WriteFile(p, tc.data, tc.mode); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(p, tc.mode); err != nil {
				t.Fatal(err)
			}
			if _, err := LoadOrCreate(dir); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestLoadAcceptsStricterMode(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "secret.key")
	if err := os.WriteFile(p, make([]byte, 32), 0o400); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadOrCreate(dir); err != nil {
		t.Fatal(err)
	}
}

func TestLoadFailsWhenDirMissing(t *testing.T) {
	if _, err := LoadOrCreate(filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Fatal("expected error")
	}
}

// A first write that fails (disk full, file size limit) must not leave a partial secret.key behind: the next start
// would read 0 bytes and refuse to run until an operator deleted the file by hand (#1363).
func TestFailedFirstWriteLeavesNothingBehind(t *testing.T) {
	dir := t.TempDir()
	var old syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &old); err != nil {
		t.Skip(err)
	}
	lim := old
	lim.Cur = 0
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &lim); err != nil {
		t.Skip(err)
	}
	_, err := LoadOrCreate(dir)
	if rerr := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &old); rerr != nil {
		t.Fatal(rerr)
	}
	if err == nil {
		t.Skip("the file size limit did not make the write fail")
	}
	if entries, rerr := os.ReadDir(dir); rerr != nil || len(entries) != 0 {
		t.Fatalf("failed first start left %v (%v)", entries, rerr)
	}
	if _, err := LoadOrCreate(dir); err != nil {
		t.Fatalf("later start blocked: %v", err)
	}
}

// The key is written to a temp file and linked to secret.key, so no temp file may remain after a successful start.
func TestLoadOrCreateLeavesOnlyTheKeyFile(t *testing.T) {
	dir := t.TempDir()
	if _, err := LoadOrCreate(dir); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != KeyFile {
		t.Fatalf("data dir holds %v (%v), want only %s", entries, err, KeyFile)
	}
}

// Two starts on a fresh directory must end with one key: the start that loses the race uses the winner's key
// instead of replacing it (O_EXCL did this before the key went through a temp file).
func TestLoadOrCreateKeepsAKeyCreatedMeanwhile(t *testing.T) {
	dir := t.TempDir()
	winner := bytes.Repeat([]byte{7}, keySize)
	t.Cleanup(func() { linkFile = os.Link })
	linkFile = func(oldname, newname string) error {
		if err := os.WriteFile(newname, winner, 0o600); err != nil {
			t.Fatal(err)
		}
		return os.Link(oldname, newname)
	}
	box, err := LoadOrCreate(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, KeyFile)); err != nil || !bytes.Equal(got, winner) {
		t.Fatalf("key was replaced: %x %v", got, err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Fatalf("data dir holds %v, want only %s", entries, KeyFile)
	}
	// The loser must also seal with the winner's key, not with the one it generated: a password it stores now has to
	// open after the next start, which reads the key from disk.
	linkFile = os.Link
	onDisk, err := LoadOrCreate(dir)
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := box.Seal("pw")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := onDisk.Open(sealed); err != nil || got != "pw" {
		t.Fatalf("the returned box does not use the key on disk: %q %v", got, err)
	}
}

// A secret.key that exists as a name but reads as missing (a dangling symlink) makes the link fail with EEXIST on
// every try. LoadOrCreate must retry once and then name the file, not recurse until the stack overflows.
func TestLoadOrCreateStopsOnADanglingKeySymlink(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, KeyFile)
	if err := os.Symlink(filepath.Join(dir, "gone"), path); err != nil {
		t.Skip(err)
	}
	_, err := LoadOrCreate(dir)
	if err == nil || !strings.Contains(err.Error(), path) {
		t.Fatalf("err = %v, want an error naming %s", err, path)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Fatalf("data dir holds %v, want only the symlink", entries)
	}
}

// A file system without hard links still gets a key: vfat answers EPERM, others ENOTSUP or EOPNOTSUPP.
func TestLoadOrCreateWithoutHardLinks(t *testing.T) {
	t.Cleanup(func() { linkFile = os.Link })
	for _, linkErr := range []error{syscall.EPERM, syscall.EXDEV, syscall.ENOTSUP, syscall.EOPNOTSUPP, syscall.ENOSYS} {
		dir := t.TempDir()
		linkFile = func(oldname, newname string) error {
			return &os.LinkError{Op: "link", Old: oldname, New: newname, Err: linkErr}
		}
		if _, err := LoadOrCreate(dir); err != nil {
			t.Fatalf("%v: %v", linkErr, err)
		}
		if fi, err := os.Stat(filepath.Join(dir, KeyFile)); err != nil || fi.Size() != keySize || fi.Mode().Perm() != 0o600 {
			t.Fatalf("%v: key file: %v %v", linkErr, fi, err)
		}
	}
}

// Any other link error (EACCES, EIO) is a real failure. The rename fallback must not cover it: rename replaces an
// existing secret.key, so a concurrent first start could end with two keys, and the error itself would be hidden.
func TestLoadOrCreateReturnsOtherLinkErrors(t *testing.T) {
	t.Cleanup(func() { linkFile = os.Link })
	for _, linkErr := range []error{syscall.EACCES, syscall.EIO} {
		dir := t.TempDir()
		linkFile = func(oldname, newname string) error {
			return &os.LinkError{Op: "link", Old: oldname, New: newname, Err: linkErr}
		}
		if _, err := LoadOrCreate(dir); !errors.Is(err, linkErr) {
			t.Fatalf("link error %v: LoadOrCreate returned %v", linkErr, err)
		}
		if entries, _ := os.ReadDir(dir); len(entries) != 0 {
			t.Fatalf("link error %v left %v", linkErr, entries)
		}
	}
}

// A directory that cannot be fsynced (vboxsf, some 9p mounts) must not stop the first start, a real I/O error must.
func TestDirectorySyncErrors(t *testing.T) {
	if err := syncDirectory(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if err := syncDirectory(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("a missing directory was synced")
	}
	for _, err := range []error{syscall.EINVAL, syscall.ENOTSUP, syscall.ENOSYS} {
		if got := ignoreUnsupportedSync(err); got != nil {
			t.Errorf("%v of the directory sync is an error: %v", err, got)
		}
	}
	t.Cleanup(func() { syncDir = syncDirectory })
	syncDir = func(string) error { return syscall.EIO }
	if _, err := LoadOrCreate(t.TempDir()); !errors.Is(err, syscall.EIO) {
		t.Fatalf("EIO of the directory sync: %v", err)
	}
}
