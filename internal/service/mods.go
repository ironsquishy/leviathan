package service

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"time"

	"github.com/ironsquishy/leviathan/internal/games"
	"github.com/ironsquishy/leviathan/internal/mods"
	"github.com/ironsquishy/leviathan/internal/store"
)

// ErrNoMods is returned for a game without a mods folder, such as
// Project Zomboid, whose mods come from the Steam Workshop instead.
var ErrNoMods = errors.New("this game has no mods folder")

// ModFile is one file in a server's mods folder.
type ModFile struct {
	Name       string
	Size       int64
	ModifiedAt time.Time
}

// Mods lists the files in server id's mods folder.
func (s *Servers) Mods(ctx context.Context, id int64) ([]ModFile, error) {
	dir, err := s.modsFolder(ctx, id, PermServerView)
	if err != nil {
		return nil, err
	}

	files, err := dir.List()
	if err != nil {
		return nil, err
	}
	out := make([]ModFile, 0, len(files))
	for _, f := range files {
		out = append(out, ModFile(f))
	}
	return out, nil
}

// UploadMod saves r as name in server id's mods folder, replacing a file
// with the same name. The game picks it up the next time it starts.
func (s *Servers) UploadMod(ctx context.Context, id int64, name string, r io.Reader) (ModFile, error) {
	dir, err := s.modsFolder(ctx, id, PermServerMods)
	if err != nil {
		return ModFile{}, err
	}

	f, err := dir.Save(name, r)
	if err != nil {
		return ModFile{}, err
	}
	return ModFile(f), nil
}

// DeleteMod removes one file from server id's mods folder.
func (s *Servers) DeleteMod(ctx context.Context, id int64, name string) error {
	dir, err := s.modsFolder(ctx, id, PermServerMods)
	if err != nil {
		return err
	}
	return dir.Remove(name)
}

// modsFolder checks p, then opens the mods folder of server id.
func (s *Servers) modsFolder(ctx context.Context, id int64, p Permission) (mods.Dir, error) {
	if _, err := requirePermission(ctx, p); err != nil {
		return mods.Dir{}, err
	}

	r, err := s.store.GetServer(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return mods.Dir{}, ErrServerNotFound
	}
	if err != nil {
		return mods.Dir{}, err
	}
	tmpl, err := games.Get(r.Game)
	if err != nil {
		return mods.Dir{}, err
	}

	path := s.modsDir(r.Name, tmpl)
	if path == "" {
		return mods.Dir{}, ErrNoMods
	}
	return mods.Open(path)
}

// modsDir is where server name keeps its mod files on the host, or "" if
// its game has no mods folder or the mods manager is off. Like volumes, it
// depends only on the name, so a recreated container finds the same files.
func (s *Servers) modsDir(name string, tmpl games.Template) string {
	if s.modsRoot == "" || tmpl.ModsPath == "" {
		return ""
	}
	return filepath.Join(s.modsRoot, name)
}
