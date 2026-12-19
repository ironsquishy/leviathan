// Package mods manages the files in one server's mods folder. The folder
// lives on the host and is mounted into the game's container, so Leviathan
// can change it with plain file operations, even while the server is off.
package mods

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
)

// MaxFileSize is the largest mod file accepted (256 MB).
const MaxFileSize = 256 << 20

var (
	// ErrInvalidName is returned for a file name that isn't a plain,
	// safe name such as "sodium-0.6.jar".
	ErrInvalidName = errors.New("file name must be 1-128 letters, digits, dots, dashes, underscores, spaces, + or parentheses, and not start with a dot")

	// ErrTooLarge is returned when an upload is bigger than MaxFileSize.
	ErrTooLarge = errors.New("file is larger than 256 MB")

	// ErrNotFound is returned when deleting a file that isn't there.
	ErrNotFound = errors.New("mod file not found")
)

// namePattern allows ordinary file names only: no slashes, so no folders
// and no "../" tricks. os.Root below is a second, independent guard.
var namePattern = regexp.MustCompile(`^[A-Za-z0-9_+() -][A-Za-z0-9._+() -]{0,127}$`)

// File is one file in a mods folder.
type File struct {
	Name       string
	Size       int64
	ModifiedAt time.Time
}

// Dir is one server's mods folder on the host.
type Dir struct {
	path string
}

// Open returns the mods folder at path, creating it if needed.
func Open(path string) (Dir, error) {
	if err := os.MkdirAll(path, 0o755); err != nil {
		return Dir{}, fmt.Errorf("create mods folder: %w", err)
	}
	return Dir{path: path}, nil
}

// Path is the folder's location on the host, for mounting into Docker.
func (d Dir) Path() string { return d.path }

// List returns the files in the folder, sorted by name. Subfolders and
// hidden files are skipped.
func (d Dir) List() ([]File, error) {
	entries, err := os.ReadDir(d.path)
	if err != nil {
		return nil, fmt.Errorf("list mods: %w", err)
	}

	files := []File{}

	for _, e := range entries {
		if !e.Type().IsRegular() || strings.HasPrefix(e.Name(), ".") {
			continue
		}

		info, err := e.Info()
		if err != nil {
			return nil, fmt.Errorf("list mods: %w", err)
		}
		files = append(files, File{Name: e.Name(), Size: info.Size(), ModifiedAt: info.ModTime().UTC()})
	}
	slices.SortFunc(files, func(a, b File) int { return strings.Compare(a.Name, b.Name) })
	return files, nil
}

// Save writes r to the folder as name, replacing any file with that name.
// It writes to a hidden temporary file first and renames it at the end, so
// the game never sees half a file, and a failed upload leaves nothing.
func (d Dir) Save(name string, r io.Reader) (File, error) {
	if !namePattern.MatchString(name) {
		return File{}, ErrInvalidName
	}

	// os.Root confines every operation to the folder: even a name that
	// slipped past the pattern couldn't reach outside it.
	root, err := os.OpenRoot(d.path)
	if err != nil {
		return File{}, fmt.Errorf("open mods folder: %w", err)
	}
	defer root.Close()

	tmp := ".upload-" + name
	f, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return File{}, fmt.Errorf("save mod: %w", err)
	}

	// Copy one byte past the limit: if that byte arrives, it's too big.
	n, err := io.Copy(f, io.LimitReader(r, MaxFileSize+1))
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err == nil && n > MaxFileSize {
		err = ErrTooLarge
	}
	if err == nil {
		err = root.Rename(tmp, name)
	}
	if err != nil {
		_ = root.Remove(tmp)
		if errors.Is(err, ErrTooLarge) {
			return File{}, err
		}
		return File{}, fmt.Errorf("save mod: %w", err)
	}

	info, err := root.Stat(name)
	if err != nil {
		return File{}, fmt.Errorf("save mod: %w", err)
	}

	return File{Name: name, Size: info.Size(), ModifiedAt: info.ModTime().UTC()}, nil
}

// Remove deletes one file from the folder.
func (d Dir) Remove(name string) error {
	if !namePattern.MatchString(name) {
		return ErrInvalidName
	}

	root, err := os.OpenRoot(d.path)
	if err != nil {
		return fmt.Errorf("open mods folder: %w", err)
	}
	defer root.Close()

	if err := root.Remove(name); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return ErrNotFound
		}
		return fmt.Errorf("remove mod: %w", err)
	}

	return nil
}
