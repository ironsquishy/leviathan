package service

import (
	"context"
	"fmt"
	"os"

	"github.com/ironsquishy/leviathan/internal/games"
)

// PurgeReport says what Purge removed.
type PurgeReport struct {
	Containers int // game containers, including strays
	Volumes    int // save volumes
}

// Purge removes every game server's container, saves and mods: the Docker
// side of `leviathan uninstall --purge`. Database rows are left; the data
// folder is deleted after this.
//
// It checks no permissions. Only the CLI, run with root on the machine,
// calls it; it's not reachable from the web.
func (s *Servers) Purge(ctx context.Context) (PurgeReport, error) {
	var report PurgeReport

	rows, err := s.store.ListServers(ctx)
	if err != nil {
		return report, err
	}
	for _, r := range rows {
		if r.ContainerID != "" {
			if err := s.docker.RemoveContainer(ctx, r.ContainerID); err != nil {
				return report, fmt.Errorf("purge %s: %w", r.Name, err)
			}
			report.Containers++
		}

		tmpl, err := games.Get(r.Game)
		if err != nil {
			continue // unknown game: no way to know its volumes
		}
		for i := range tmpl.Volumes {
			if err := s.docker.RemoveVolume(ctx, volumeName(r.Name, i)); err != nil {
				return report, fmt.Errorf("purge %s: %w", r.Name, err)
			}
			report.Volumes++
		}
		if dir := s.modsDir(r.Name, tmpl); dir != "" {
			if err := os.RemoveAll(dir); err != nil {
				return report, fmt.Errorf("purge %s: %w", r.Name, err)
			}
		}
	}

	// Containers Leviathan made but no longer has a row for.
	strays, err := s.docker.ManagedContainers(ctx)
	if err != nil {
		return report, err
	}
	for _, c := range strays {
		if err := s.docker.RemoveContainer(ctx, c.ID); err != nil {
			return report, fmt.Errorf("purge %s: %w", c.Name, err)
		}
		report.Containers++
	}
	return report, nil
}
