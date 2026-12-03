// Package secretbox encrypts small secrets (device HTTP passwords) at rest
// with AES-256-GCM. The key is a random 32-byte file in the data directory
// (<data>/secret.key, mode 0600), created on first start. A leaked database
// file alone therefore does not leak device passwords.
package secretbox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

// KeyFile is the key's file name inside the data directory.
const KeyFile = "secret.key"

const keySize = 32

// Box seals and opens values with one key.
type Box interface {
	Seal(plaintext string) (string, error) // returns base64(nonce||ciphertext)
	Open(sealed string) (string, error)
}

type gcmBox struct{ aead cipher.AEAD }

// LoadOrCreate reads <dataDir>/secret.key or creates it with 32 random bytes.
// An existing file of the wrong size or with a mode broader than 0600 is an
// error: a new key would orphan every stored password.
func LoadOrCreate(dataDir string) (Box, error) {
	path := filepath.Join(dataDir, KeyFile)
	key, err := os.ReadFile(path) //nolint:gosec // path is <data dir>/secret.key, operator configuration
	switch {
	case errors.Is(err, fs.ErrNotExist):
		key = make([]byte, keySize)
		if _, err := rand.Read(key); err != nil {
			return nil, fmt.Errorf("secretbox: generate key: %w", err)
		}
		switch err := writeKeyFile(dataDir, path, key); {
		case errors.Is(err, fs.ErrExist): // another start created the key meanwhile: use it
			return LoadOrCreate(dataDir)
		case err != nil:
			return nil, err
		}
	case err != nil:
		return nil, fmt.Errorf("secretbox: read key file: %w", err)
	default:
		fi, err := os.Stat(path)
		if err != nil {
			return nil, fmt.Errorf("secretbox: stat key file: %w", err)
		}
		if fi.Mode().Perm()&0o077 != 0 {
			return nil, fmt.Errorf("secretbox: %s has mode %04o, must be 0600", path, fi.Mode().Perm())
		}
		if len(key) != keySize {
			return nil, fmt.Errorf("secretbox: %s has %d bytes, want %d", path, len(key), keySize)
		}
	}
	blk, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("secretbox: %w", err)
	}
	aead, err := cipher.NewGCM(blk)
	if err != nil {
		return nil, fmt.Errorf("secretbox: %w", err)
	}
	return &gcmBox{aead: aead}, nil
}

// Seams of writeKeyFile for the tests.
var (
	linkFile = os.Link
	syncDir  = syncDirectory
)

// writeKeyFile makes path appear with all of key or not at all: the key goes to a temp file in the same directory,
// is fsynced, linked to path, and the directory is fsynced. A failed or interrupted write therefore never leaves a
// short secret.key that would block every later start (#1363). The link fails with fs.ErrExist when another start
// created the key first (as O_EXCL did), and the caller then uses that key. The temp file is always removed.
func writeKeyFile(dir, path string, key []byte) error {
	f, err := os.CreateTemp(dir, KeyFile+".*.tmp") // mode 0600
	if err != nil {
		return fmt.Errorf("secretbox: create key file: %w", err)
	}
	tmp := f.Name()
	defer os.Remove(tmp) //nolint:errcheck // the key is already installed or the write is already failing
	if _, err = f.Write(key); err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		if err = linkFile(tmp, path); errors.Is(err, fs.ErrExist) {
			return err
		} else if err != nil {
			err = os.Rename(tmp, path) // a file system without hard links; only there a concurrent first start could be replaced
		}
	}
	if err == nil {
		err = syncDir(dir) // the new entry is durable only once the directory is
	}
	if err != nil {
		return fmt.Errorf("secretbox: write key file: %w", err)
	}
	return nil
}

// syncDirectory fsyncs dir. A file system that cannot (vboxsf, some 9p and SMB mounts answer EINVAL, ENOTSUP or
// ENOSYS) has nothing to wait for, so that is not an error; EIO and the like are.
func syncDirectory(dir string) error {
	d, err := os.Open(dir) //nolint:gosec // the data directory, operator configuration
	if err != nil {
		return err
	}
	defer d.Close() //nolint:errcheck // read-only handle
	return ignoreUnsupportedSync(d.Sync())
}

func ignoreUnsupportedSync(err error) error {
	if errors.Is(err, errors.ErrUnsupported) || errors.Is(err, syscall.EINVAL) {
		return nil
	}
	return err
}

func (b *gcmBox) Seal(plaintext string) (string, error) {
	nonce := make([]byte, b.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("secretbox: nonce: %w", err)
	}
	return base64.StdEncoding.EncodeToString(b.aead.Seal(nonce, nonce, []byte(plaintext), nil)), nil
}

func (b *gcmBox) Open(sealed string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(sealed)
	if err != nil {
		return "", errors.New("secretbox: sealed value is not base64")
	}
	ns := b.aead.NonceSize()
	if len(raw) < ns+b.aead.Overhead() {
		return "", errors.New("secretbox: sealed value too short")
	}
	pt, err := b.aead.Open(nil, raw[:ns], raw[ns:], nil)
	if err != nil {
		return "", errors.New("secretbox: cannot open (wrong key or corrupted data)")
	}
	return string(pt), nil
}
