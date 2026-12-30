package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"time"

	"github.com/ironsquishy/leviathan/internal/docker"
	"github.com/ironsquishy/leviathan/internal/games"
	"github.com/ironsquishy/leviathan/internal/store"
)

// createTimeout bounds a whole create, including the first image
// download, which can be several hundred MB.
const createTimeout = 10 * time.Minute

// serverNamePattern: lowercase letters, digits and dashes, 1 to 32
// characters, starting with a letter or digit. The name becomes part of
// Docker container and volume names, which have similar rules.
var serverNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)

// ErrInvalidServerName is returned for a name that doesn't match
// serverNamePattern.
var ErrInvalidServerName = errors.New("server name must be 1-32 lowercase letters, digits or dashes")

// CreateInput is what a user fills in to create a server.
type CreateInput struct {
	Name     string
	Game     string            // template key, e.g. "minecraft"
	Settings map[string]string // only the settings the user changed
	Limits   store.Limits
}

// Create makes a new game server: it saves the server, then pulls the
// image and creates the container (stopped). If Docker fails, the saved
// server is deleted again, so nothing half-made is left behind.
func (s *Servers) Create(ctx context.Context, in CreateInput) (Server, error) {
	user, err := requirePermission(ctx, PermServerCreate)
	if err != nil {
		return Server{}, err
	}
	if !serverNamePattern.MatchString(in.Name) {
		return Server{}, ErrInvalidServerName
	}

	tmpl, err := games.Get(in.Game)
	if err != nil {
		return Server{}, err
	}

	settings, err := tmpl.Resolve(in.Settings)
	if err != nil {
		return Server{}, err
	}

	if err := s.checkLimits(ctx, in.Limits, settings); err != nil {
		return Server{}, err
	}

	// 1. Pick host ports no other pod uses, so two pods of one game can
	// run side by side.
	ports, err := s.pickPorts(ctx, tmpl)
	if err != nil {
		return Server{}, err
	}

	// 2. Save first: the database's UNIQUE and PRIMARY KEY rules reserve
	// the name and host ports before Docker does any slow work.
	srv := store.Server{
		Name:      in.Name,
		Game:      tmpl.Key,
		CreatedBy: user.ID,
		Ports:     ports,
		Settings:  settings,
		Limits:    in.Limits,
	}
	id, err := s.store.CreateServer(ctx, srv)
	if err != nil {
		return Server{}, err // includes store.ErrServerNameTaken and store.ErrPortInUse
	}

	srv.ID = id

	// 3. Create the container. Use a timeout of our own on top of ctx.
	dctx, cancel := context.WithTimeout(ctx, createTimeout)
	defer cancel()

	containerID, err := s.docker.CreateContainer(dctx, s.containerSpec(srv, tmpl))
	if err == nil {
		err = s.store.SetContainerID(ctx, id, containerID)
		if err != nil {
			s.undo(id, containerID)
		}
	} else {
		s.undo(id, "")
	}
	if err != nil {
		return Server{}, fmt.Errorf("create %s: %w", in.Name, err)
	}
	s.audit.Record(ctx, Entry{Action: ActionServerCreate, Target: in.Name, Detail: "game " + tmpl.Key})

	row, err := s.store.GetServer(ctx, id)
	if err != nil {
		return Server{}, err
	}

	return s.withStatus(ctx, row), nil
}

// pickPorts returns the template's ports, moved up past any that other
// pods have reserved or other containers are using. Two creates at once
// could still pick the same port; the database's PRIMARY KEY then turns
// the second one away with store.ErrPortInUse.
func (s *Servers) pickPorts(ctx context.Context, tmpl games.Template) ([]store.Port, error) {
	existing, err := s.store.ListServers(ctx)
	if err != nil {
		return nil, fmt.Errorf("list servers: %w", err)
	}

	published, err := s.docker.PublishedPorts(ctx)
	if err != nil {
		return nil, err
	}

	want := make([]store.Port, 0, len(tmpl.Ports))
	for _, p := range tmpl.Ports {
		want = append(want, store.Port(p))
	}

	return freePorts(want, usedPorts(existing, published))
}

// undo removes a half-created server. It uses a fresh context, because
// the request's may already be cancelled, which is often why we're here.
func (s *Servers) undo(id int64, containerID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if containerID != "" {
		if err := s.docker.RemoveContainer(ctx, containerID); err != nil {
			slog.Error("undo create: remove container", "id", containerID, "err", err)
		}
	}
	if err := s.store.DeleteServer(ctx, id); err != nil {
		slog.Error("undo create: delete server", "id", id, "err", err)
	}
}

// containerSpec turns a server and its template into what Docker needs.
// Names are prefixed with "leviathan-" so they're easy to spot in
// `docker ps` and `docker volume ls`.
func (s *Servers) containerSpec(srv store.Server, tmpl games.Template) docker.ContainerSpec {
	spec := docker.ContainerSpec{
		Name:    "leviathan-" + srv.Name,
		Image:   tmpl.Image,
		Env:     tmpl.EnvFor(srv.Settings),
		Volumes: map[string]string{},
		Labels:  map[string]string{docker.LabelServerID: strconv.FormatInt(srv.ID, 10)},

		MemoryMB: srv.Limits.MemoryMB,
		CPUCores: srv.Limits.CPUCores,
	}

	for _, p := range srv.Ports {
		spec.Ports = append(spec.Ports, docker.PortBinding(p))

	}
	for i, target := range tmpl.Volumes {
		spec.Volumes[volumeName(srv.Name, i)] = target
	}
	if dir := s.modsDir(srv.Name, tmpl); dir != "" {
		spec.Binds = map[string]string{dir: tmpl.ModsPath}
	}
	return spec
}

// volumeName is the Docker volume for a server's i-th save folder. It
// depends only on the server name, so a new server with the name of a
// deleted one (whose data was kept) picks up the old saves again.
func volumeName(server string, i int) string {
	return fmt.Sprintf("leviathan-%s-%d", server, i)
}
