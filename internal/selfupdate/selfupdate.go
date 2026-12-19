// Package selfupdate finds, downloads and installs Leviathan releases from
// GitHub: the same files and checks as install.sh, in Go.
package selfupdate

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// maxDownload caps a release archive (the binary is about 18 MB).
const maxDownload = 200 << 20

// ErrNotFound means GitHub has no such release or file. A private repo
// answers the same way, since downloads need a login there.
var ErrNotFound = errors.New("not found")

// ErrChecksum means a download doesn't match checksums.txt.
var ErrChecksum = errors.New("checksum mismatch: the download is damaged or was tampered with")

// Release is one downloaded and verified release.
type Release struct {
	Version string
	Binary  []byte // the leviathan executable
	Unit    []byte // packaging/leviathan.service
}

// Client talks to GitHub. The zero value isn't usable; use New.
type Client struct {
	Repo   string // "owner/name"
	API    string // https://api.github.com, or a test server
	Web    string // https://github.com, or a test server
	HTTP   *http.Client
	GOOS   string
	GOARCH string
}

// New returns a Client for repo's GitHub releases.
func New(repo, goos, goarch string) *Client {
	return &Client{
		Repo:   repo,
		API:    "https://api.github.com",
		Web:    "https://github.com",
		HTTP:   &http.Client{Timeout: 5 * time.Minute},
		GOOS:   goos,
		GOARCH: goarch,
	}
}

// Latest returns the tag of the newest release, e.g. "v0.2.0".
func (c *Client) Latest(ctx context.Context) (string, error) {
	body, err := c.get(ctx, fmt.Sprintf("%s/repos/%s/releases/latest", c.API, c.Repo))
	if errors.Is(err, ErrNotFound) {
		return "", fmt.Errorf("no releases found for %s (is the repo public, and has a version been tagged?)", c.Repo)
	}
	if err != nil {
		return "", fmt.Errorf("find latest release: %w", err)
	}

	var rel struct {
		TagName string `json:"tag_name"`
	}
	if err := json.Unmarshal(body, &rel); err != nil || rel.TagName == "" {
		return "", errors.New("find latest release: unexpected answer from GitHub")
	}
	return rel.TagName, nil
}

// Download fetches version's archive for this machine, checks it against
// the release's checksums.txt and unpacks it.
func (c *Client) Download(ctx context.Context, version string) (Release, error) {
	asset := fmt.Sprintf("leviathan_%s_%s.tar.gz", c.GOOS, c.GOARCH)
	base := fmt.Sprintf("%s/%s/releases/download/%s", c.Web, c.Repo, version)

	sums, err := c.get(ctx, base+"/checksums.txt")
	if err != nil {
		return Release{}, fmt.Errorf("download checksums: %w", err)
	}
	want, err := checksumFor(sums, asset)
	if err != nil {
		return Release{}, err
	}

	archive, err := c.get(ctx, base+"/"+asset)
	if err != nil {
		return Release{}, fmt.Errorf("download %s: %w", asset, err)
	}
	got := sha256.Sum256(archive)
	if hex.EncodeToString(got[:]) != want {
		return Release{}, ErrChecksum
	}

	rel, err := unpack(archive)
	if err != nil {
		return Release{}, fmt.Errorf("unpack %s: %w", asset, err)
	}
	rel.Version = version
	return rel, nil
}

// get returns the body of a successful GET, up to maxDownload bytes.
func (c *Client) get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("GET %s: %w", url, ErrNotFound)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxDownload+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxDownload {
		return nil, fmt.Errorf("GET %s: larger than %d MB", url, maxDownload>>20)
	}
	return body, nil
}

// checksumFor finds asset's SHA-256 in a checksums.txt, whose lines look
// like "<hex>  leviathan_linux_amd64.tar.gz".
func checksumFor(sums []byte, asset string) (string, error) {
	sc := bufio.NewScanner(bytes.NewReader(sums))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 2 && fields[1] == asset {
			return strings.ToLower(fields[0]), nil
		}
	}
	return "", fmt.Errorf("%s is not in checksums.txt", asset)
}

// unpack pulls the binary and the systemd unit out of a .tar.gz.
func unpack(archive []byte) (Release, error) {
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return Release{}, err
	}
	defer gz.Close()

	var rel Release
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return Release{}, err
		}

		var dst *[]byte
		switch h.Name {
		case "leviathan":
			dst = &rel.Binary
		case "packaging/leviathan.service":
			dst = &rel.Unit
		default:
			continue
		}
		if *dst, err = io.ReadAll(io.LimitReader(tr, maxDownload)); err != nil {
			return Release{}, err
		}
	}

	if len(rel.Binary) == 0 {
		return Release{}, errors.New("no leviathan binary in the archive")
	}
	return rel, nil
}

// ReplaceFile writes data to path with mode, safely: it writes a temporary
// file in the same folder and renames it over path, so path is always
// either the old file or the whole new one. A running program keeps using
// the old file until it restarts.
func ReplaceFile(path string, data []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".new-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), mode); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
