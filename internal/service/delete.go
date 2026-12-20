package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/ironsquishy/leviathan/internal/games"
	"github.com/ironsquishy/leviathan/internal/store"
)

// deleteTimeout bounds a delete. Force-removing a running container is
// quick; Docker doesn't wait for the game to save.
const deleteTimeout = time.Minute

// Delete removes a server: first its container, then its save volumes
// (only if deleteData is true), then its database row. Every step is safe
// to repeat, so if one fails the user can just try again.
func (s *Servers) Delete(ctx context.Context, id int64, deleteData bool) error {
	if _, err := requirePermission(ctx, PermServerDelete); err != nil {
		return err
	}

	r, err := s.store.GetServer(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return ErrServerNotFound
	}
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()

	if r.ContainerID != "" {
		if err := s.docker.RemoveContainer(ctx, r.ContainerID); err != nil {
			return fmt.Errorf("delete %s: %w", r.Name, err)
		}
	}

	if deleteData {
		// The template says how many save folders (volumes) there are.
		tmpl, err := games.Get(r.Game)
		if err != nil {
			return fmt.Errorf("delete data of %s: %w", r.Name, err)
		}
		for i := range tmpl.Volumes {
			if err := s.docker.RemoveVolume(ctx, volumeName(r.Name, i)); err != nil {
				return fmt.Errorf("delete data of %s: %w", r.Name, err)
			}
		}
		if dir := s.modsDir(r.Name, tmpl); dir != "" {
			if err := os.RemoveAll(dir); err != nil {
				return fmt.Errorf("delete mods of %s: %w", r.Name, err)
			}
		}
	}

	// Last, so a failure above leaves the server listed (as MISSING) and
	// the delete can be retried. Its ports go too (ON DELETE CASCADE).
	if err := s.store.DeleteServer(ctx, id); err != nil {
		return err
	}

	detail := "saves kept"
	if deleteData {
		detail = "saves and mods deleted"
	}
	s.audit.Record(ctx, Entry{Action: ActionServerDelete, Target: r.Name, Detail: detail})
	return nil
}
