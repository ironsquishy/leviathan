package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/ironsquishy/leviathan/internal/docker"
	"github.com/ironsquishy/leviathan/internal/games"
	"github.com/ironsquishy/leviathan/internal/store"
)

// UpdateSettings changes some of a server's game settings and recreates
// its container so they take effect. Saves live in volumes, so they're
// kept. A running server is stopped (so the game saves), replaced and
// started again.
//
// changes holds only the settings being changed. An empty value for a
// secret setting means "keep the current one", because the form never
// receives secrets and so sends them back empty.
func (s *Servers) UpdateSettings(ctx context.Context, id int64, changes map[string]string) (Server, error) {
	if _, err := requirePermission(ctx, PermServerConfig); err != nil {
		return Server{}, err
	}

	r, err := s.store.GetServer(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return Server{}, ErrServerNotFound
	}
	if err != nil {
		return Server{}, err
	}
	tmpl, err := games.Get(r.Game)
	if err != nil {
		return Server{}, err
	}

	settings, err := tmpl.Resolve(merge(tmpl, r.Settings, changes))
	if err != nil {
		return Server{}, err
	}
	if maps.Equal(settings, r.Settings) {
		return s.withStatus(ctx, r), nil // nothing changed, keep the container
	}

	if err := checkGameMemory(r.Limits, settings); err != nil {
		return Server{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, createTimeout) // may pull a new image
	defer cancel()

	next := r
	next.Settings = settings
	if err := s.replaceContainer(ctx, r, next, tmpl); err != nil {
		return Server{}, fmt.Errorf("update settings of %s: %w", r.Name, err)
	}
	// Only the keys: values may be passwords.
	s.audit.Record(ctx, Entry{Action: ActionServerSettings, Target: r.Name, Detail: "changed " + changedKeys(r.Settings, settings)})

	r, err = s.store.GetServer(ctx, id)
	if err != nil {
		return Server{}, err
	}
	return s.withStatus(ctx, r), nil
}

// merge starts from the current values the template still knows about,
// then applies changes. Unknown keys in changes are kept, so Resolve can
// reject them.
func merge(tmpl games.Template, current, changes map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range current {
		if tmpl.Has(k) {
			out[k] = v
		}
	}
	for k, v := range changes {
		if v == "" && tmpl.IsSecret(k) {
			continue // keep the current secret
		}
		out[k] = v
	}
	return out
}

// changedKeys lists the settings whose value differs, sorted, like
// "difficulty, motd".
func changedKeys(old, updated map[string]string) string {
	var keys []string
	for k, v := range updated {
		if old[k] != v {
			keys = append(keys, k)
		}
	}
	for k := range old {
		if _, ok := updated[k]; !ok {
			keys = append(keys, k) // removed
		}
	}
	slices.Sort(keys)
	return strings.Join(keys, ", ")
}

// replaceContainer swaps r's container for one built from next, which is r
// with other settings or limits, and saves them. If the new one can't be
// made, it puts back the old one, so a failed update doesn't leave the
// server broken.
func (s *Servers) replaceContainer(ctx context.Context, r, next store.Server, tmpl games.Template) error {
	wasRunning := false
	if r.ContainerID != "" {
		state, err := s.docker.ContainerState(ctx, r.ContainerID)
		switch {
		case err == nil:
			wasRunning = statusFromDocker(state) == StatusRunning
		case !errors.Is(err, docker.ErrNotFound):
			return err // Docker is down: change nothing
		}

		if wasRunning {
			// Stop first: removing a running container kills the game
			// without letting it save.
			if err := s.docker.StopContainer(ctx, r.ContainerID); err != nil {
				return err
			}
		}
		if err := s.docker.RemoveContainer(ctx, r.ContainerID); err != nil {
			return err
		}
	}

	containerID, err := s.docker.CreateContainer(ctx, s.containerSpec(next, tmpl))
	if err == nil {
		err = s.store.ReplaceContainer(ctx, r.ID, containerID, next.Settings, next.Limits)
		if err != nil {
			_ = s.docker.RemoveContainer(ctx, containerID)
		}
	}
	if err != nil {
		s.restore(r, tmpl, wasRunning)
		return err
	}

	if wasRunning {
		return s.docker.StartContainer(ctx, containerID)
	}
	return nil
}

// restore recreates r's container the way it was after a failed
// update. Like undo, it uses a fresh context and only logs its own errors.
func (s *Servers) restore(r store.Server, tmpl games.Template, start bool) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	containerID, err := s.docker.CreateContainer(ctx, s.containerSpec(r, tmpl))
	if err == nil {
		err = s.store.ReplaceContainer(ctx, r.ID, containerID, r.Settings, r.Limits)
	}
	if err == nil && start {
		err = s.docker.StartContainer(ctx, containerID)
	}
	if err != nil {
		slog.Error("restore container after failed update", "server", r.Name, "err", err)
	}
}
