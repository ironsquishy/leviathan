package auth

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestBox(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret.key")
	box, err := OpenBox(path)
	if err != nil {
		t.Fatalf("OpenBox: %v", err)
	}

	plain := []byte("my totp secret")
	sealed, err := box.Seal(plain, "totp:1")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed, plain) {
		t.Fatal("sealed data still shows the secret")
	}
	if again, _ := box.Seal(plain, "totp:1"); bytes.Equal(sealed, again) {
		t.Error("sealing twice gave the same bytes: the nonce isn't random")
	}

	// Opening the file again, as after a restart, uses the same key.
	box, err = OpenBox(path)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := box.Open(sealed, "totp:1"); err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("Open = %q, %v", got, err)
	}

	// Anything that doesn't match is refused.
	other, _ := OpenBox(filepath.Join(t.TempDir(), "other.key"))
	changed := bytes.Clone(sealed)
	changed[len(changed)-1] ^= 1
	for name, open := range map[string]func() ([]byte, error){
		"another user's label": func() ([]byte, error) { return box.Open(sealed, "totp:2") },
		"another key":          func() ([]byte, error) { return other.Open(sealed, "totp:1") },
		"changed data":         func() ([]byte, error) { return box.Open(changed, "totp:1") },
		"too short":            func() ([]byte, error) { return box.Open([]byte("x"), "totp:1") },
	} {
		if _, err := open(); !errors.Is(err, ErrCannotDecrypt) {
			t.Errorf("%s: err = %v, want ErrCannotDecrypt", name, err)
		}
	}
}

func TestOpenBoxKeyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret.key")
	if _, err := OpenBox(path); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 || info.Size() != 32 {
		t.Fatalf("key file = %v, %v; want 32 bytes, mode 0600", info, err)
	}

	// A damaged key file is an error, never silently replaced.
	if err := os.WriteFile(path, []byte("short"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenBox(path); err == nil {
		t.Fatal("a damaged key file was accepted")
	}
	if b, _ := os.ReadFile(path); string(b) != "short" {
		t.Error("the damaged key file was overwritten")
	}
}
