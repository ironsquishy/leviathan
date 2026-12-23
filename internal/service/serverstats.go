package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/ironsquishy/leviathan/internal/docker"
	"github.com/ironsquishy/leviathan/internal/store"
)

// Stats streams how much CPU, memory, network and disk a running server
// uses, about once a second. The channel closes when ctx is cancelled (the
// browser disconnects) or the server stops. Needs server.view, which every
// role has.
func (s *Servers) Stats(ctx context.Context, id int64) (<-chan docker.Stats, error) {
	r, err := s.serverWithContainer(ctx, id, PermServerView)
	if err != nil {
		return nil, err
	}
	if err := s.requireRunning(ctx, r); err != nil {
		return nil, err
	}

	stats, err := s.docker.WatchStats(ctx, r.ContainerID)
	if errors.Is(err, docker.ErrNotFound) {
		return nil, fmt.Errorf("%s: %w", r.Name, ErrContainerMissing)
	}

	return stats, err
}

// requireRunning returns ErrNotRunning unless r's container is running.
func (s *Servers) requireRunning(ctx context.Context, r store.Server) error {
	state, err := s.docker.ContainerState(ctx, r.ContainerID)
	if errors.Is(err, docker.ErrNotFound) {
		return fmt.Errorf("%s: %w", r.Name, ErrContainerMissing)
	}
	if err != nil {
		return err
	}
	if statusFromDocker(state) != StatusRunning {
		return ErrNotRunning
	}

	return nil
}
