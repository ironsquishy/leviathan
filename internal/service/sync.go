package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/ironsquishy/leviathan/internal/docker"
	"github.com/ironsquishy/leviathan/internal/games"
	"github.com/ironsquishy/leviathan/internal/store"
)

// SyncReport says what Sync did.
type SyncReport struct {
	Recreated []string // servers that got a new container
	Orphans   []string // Leviathan containers with no server; left alone
	Failed    []error  // servers that couldn't be fixed, one error each
}

// Sync makes Docker match the database. Leviathan runs it at startup:
//
//   - A server whose container is gone (removed by hand, or Docker was
//     reset) gets a new one, from its template and saved settings. Its
//     volumes, and so its saves, are reused.
//   - A container labelled as Leviathan's but with no server is reported,
//     never removed, because it may hold someone's data.
//
// It returns an error only if Docker or the database can't be read at all.
func (s *Servers) Sync(ctx context.Context) (SyncReport, error) {
	var report SyncReport

	rows, err := s.store.ListServers(ctx)
	if err != nil {
		return report, err
	}

	known := map[string]bool{} // container IDs that belong to a server
	for _, r := range rows {
		if r.ContainerID != "" {
			_, err := s.docker.ContainerState(ctx, r.ContainerID)
			if err == nil {
				known[r.ContainerID] = true
				continue
			}
			if !errors.Is(err, docker.ErrNotFound) {
				return report, err // Docker is down: nothing else will work
			}
		}

		id, err := s.recreate(ctx, r)
		if err != nil {
			report.Failed = append(report.Failed, fmt.Errorf("recreate %s: %w", r.Name, err))
			continue
		}

		known[id] = true
		report.Recreated = append(report.Recreated, r.Name)
	}

	managed, err := s.docker.ManagedContainers(ctx)
	if err != nil {
		return report, err
	}
	for _, c := range managed {
		if !known[c.ID] {
			report.Orphans = append(report.Orphans, c.Name)
		}
	}

	return report, nil
}

// recreate makes a new container for r and saves its ID.
func (s *Servers) recreate(ctx context.Context, r store.Server) (string, error) {
	tmpl, err := games.Get(r.Game)
	if err != nil {
		return "", err
	}

	// Resolve again: it fills in defaults for settings the template has
	// gained since the server was created.
	settings, err := tmpl.Resolve(r.Settings)
	if err != nil {
		return "", err
	}

	ctx, cancel := context.WithTimeout(ctx, createTimeout) // may pull the image
	defer cancel()

	containerID, err := s.docker.CreateContainer(ctx, s.containerSpec(r.ID, r.Name, tmpl, settings, r.Ports))
	if err != nil {
		return "", err
	}
	if err := s.store.SetContainerID(ctx, r.ID, containerID); err != nil {
		// Don't leave a container the database doesn't know about.
		if rmErr := s.docker.RemoveContainer(ctx, containerID); rmErr != nil {
			slog.Error("sync: remove container", "id", containerID, "err", rmErr)
		}
		return "", err
	}
	return containerID, nil
}
