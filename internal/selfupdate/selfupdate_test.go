package selfupdate

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// makeArchive builds a release .tar.gz holding files.
func makeArchive(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, body := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(body))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// fakeGitHub serves one release, v1.2.3, like GitHub's API and downloads.
func fakeGitHub(t *testing.T, archive []byte, sum string) *Client {
	t.Helper()
	if sum == "" {
		h := sha256.Sum256(archive)
		sum = hex.EncodeToString(h[:])
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /repos/me/lev/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"tag_name": "v1.2.3", "name": "First"}`)
	})
	mux.HandleFunc("GET /me/lev/releases/download/v1.2.3/checksums.txt", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s  leviathan_linux_arm64.tar.gz\n%s  leviathan_linux_amd64.tar.gz\n", strings.Repeat("0", 64), sum)
	})
	mux.HandleFunc("GET /me/lev/releases/download/v1.2.3/leviathan_linux_amd64.tar.gz", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(archive)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	c := New("me/lev", "linux", "amd64")
	c.API, c.Web, c.HTTP = srv.URL, srv.URL, srv.Client()
	return c
}

func TestLatestAndDownload(t *testing.T) {
	archive := makeArchive(t, map[string]string{
		"leviathan":                   "new binary",
		"packaging/leviathan.service": "[Unit]",
		"README.md":                   "ignored",
	})
	c := fakeGitHub(t, archive, "")
	ctx := context.Background()

	v, err := c.Latest(ctx)
	if err != nil || v != "v1.2.3" {
		t.Fatalf("Latest = %q, %v", v, err)
	}

	rel, err := c.Download(ctx, v)
	if err != nil {
		t.Fatalf("Download: %v", err)
	}
	if rel.Version != "v1.2.3" || string(rel.Binary) != "new binary" || string(rel.Unit) != "[Unit]" {
		t.Fatalf("got %+v", rel)
	}
}

func TestDownloadErrors(t *testing.T) {
	ctx := context.Background()
	good := makeArchive(t, map[string]string{"leviathan": "bin"})

	// A file that doesn't match its checksum is refused.
	c := fakeGitHub(t, good, strings.Repeat("a", 64))
	if _, err := c.Download(ctx, "v1.2.3"); !errors.Is(err, ErrChecksum) {
		t.Errorf("bad checksum: err = %v, want ErrChecksum", err)
	}

	// An archive without the binary is refused.
	c = fakeGitHub(t, makeArchive(t, map[string]string{"README.md": "hi"}), "")
	if _, err := c.Download(ctx, "v1.2.3"); err == nil || !strings.Contains(err.Error(), "no leviathan binary") {
		t.Errorf("no binary: err = %v", err)
	}

	// A version that doesn't exist is a clear error.
	c = fakeGitHub(t, good, "")
	if _, err := c.Download(ctx, "v9.9.9"); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing version: err = %v", err)
	}

	// No build for this CPU.
	c.GOARCH = "riscv64"
	if _, err := c.Download(ctx, "v1.2.3"); err == nil || !strings.Contains(err.Error(), "not in checksums.txt") {
		t.Errorf("unknown arch: err = %v", err)
	}
}

func TestReplaceFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "leviathan")
	if err := os.WriteFile(path, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := ReplaceFile(path, []byte("new"), 0o755); err != nil {
		t.Fatalf("ReplaceFile: %v", err)
	}
	got, _ := os.ReadFile(path)
	info, _ := os.Stat(path)
	if string(got) != "new" || info.Mode().Perm() != 0o755 {
		t.Fatalf("file = %q, mode %v", got, info.Mode().Perm())
	}

	// No temporary files left behind.
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Fatalf("folder has %d entries, want 1", len(entries))
	}
}

func TestLatestNoReleases(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler()) // what a private repo looks like
	t.Cleanup(srv.Close)
	c := New("me/lev", "linux", "amd64")
	c.API, c.HTTP = srv.URL, srv.Client()

	if _, err := c.Latest(context.Background()); err == nil || !strings.Contains(err.Error(), "no releases found") {
		t.Fatalf("err = %v, want a no-releases message", err)
	}
}
