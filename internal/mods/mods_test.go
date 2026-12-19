package mods

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveListRemove(t *testing.T) {
	d, err := Open(filepath.Join(t.TempDir(), "mc"))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := d.Save("sodium-0.6.jar", strings.NewReader("jar bytes")); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if _, err := d.Save("lithium (fabric).jar", strings.NewReader("x")); err != nil {
		t.Fatalf("Save: %v", err)
	}
	// Saving the same name again replaces the file.
	f, err := d.Save("sodium-0.6.jar", strings.NewReader("newer"))
	if err != nil || f.Size != 5 {
		t.Fatalf("replace: %+v, %v", f, err)
	}

	files, err := d.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 || files[0].Name != "lithium (fabric).jar" || files[1].Name != "sodium-0.6.jar" {
		t.Fatalf("List = %+v", files)
	}

	if err := d.Remove("sodium-0.6.jar"); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if err := d.Remove("sodium-0.6.jar"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second Remove: err = %v, want ErrNotFound", err)
	}
}

func TestBadNames(t *testing.T) {
	dir := t.TempDir()
	d, _ := Open(filepath.Join(dir, "mods"))

	for _, name := range []string{"", ".", "..", "../escape.jar", "sub/x.jar", ".hidden", `a\b.jar`, strings.Repeat("a", 200)} {
		if _, err := d.Save(name, strings.NewReader("x")); !errors.Is(err, ErrInvalidName) {
			t.Errorf("Save(%q): err = %v, want ErrInvalidName", name, err)
		}
		if err := d.Remove(name); !errors.Is(err, ErrInvalidName) {
			t.Errorf("Remove(%q): err = %v, want ErrInvalidName", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "escape.jar")); err == nil {
		t.Fatal("a file was written outside the mods folder")
	}
}

// bigReader produces n zero bytes without allocating them.
type bigReader struct{ n int64 }

func (b *bigReader) Read(p []byte) (int, error) {
	if b.n <= 0 {
		return 0, os.ErrClosed // never reached in this test
	}
	if int64(len(p)) > b.n {
		p = p[:b.n]
	}
	clear(p)
	b.n -= int64(len(p))
	return len(p), nil
}

func TestTooLarge(t *testing.T) {
	d, _ := Open(t.TempDir())

	if _, err := d.Save("huge.jar", &bigReader{n: MaxFileSize + 10}); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v, want ErrTooLarge", err)
	}
	files, _ := d.List()
	if len(files) != 0 {
		t.Fatalf("a failed upload left files behind: %+v", files)
	}
}
