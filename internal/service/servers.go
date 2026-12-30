package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ironsquishy/leviathan/internal/docker"
	"github.com/ironsquishy/leviathan/internal/games"
	"github.com/ironsquishy/leviathan/internal/store"
)

// Status is a game server's state as Leviathan reports it. Docker has
// seven container states; the dashboard only needs these.
type Status string

const (
	StatusRunning    Status = "RUNNING"
	StatusStopped    Status = "STOPPED"
	StatusRestarting Status = "RESTARTING"
	StatusNotCreated Status = "NOT_CREATED" // no container yet (created in 6d)
	StatusMissing    Status = "MISSING"     // the container was removed outside Leviathan
	StatusUnknown    Status = "UNKNOWN"     // Docker couldn't be asked
)

// statusFromDocker maps a Docker container state to a Status.
func statusFromDocker(state string) Status {
	switch state {
	case "running":
		return StatusRunning
	case "restarting":
		return StatusRestarting
	case "created", "paused", "exited", "dead", "removing":
		return StatusStopped
	default:
		return StatusUnknown
	}
}

// Port is a published port: HostPort on the machine maps to ContainerPort.
type Port struct {
	HostPort      int
	ContainerPort int
	Protocol      string
}

// Server is a game server as the rest of the app sees it, with live status.
type Server struct {
	ID        int64
	Name      string
	Game      string
	Status    Status
	Ports     []Port
	CreatedAt time.Time
	Settings  map[string]string // secret values are blanked
	Limits    store.Limits
}

var (
	// ErrServerNotFound means no server has that ID.
	ErrServerNotFound = errors.New("server not found")

	// ErrNoContainer means the server exists but has no container to run.
	ErrNoContainer = errors.New("server has no container yet")

	// ErrContainerMissing means the server's container was removed
	// outside Leviathan, so it must be recreated.
	ErrContainerMissing = errors.New("container is missing, recreate the server")
)

// serverStore is what Servers needs from the database
type serverStore interface {
	ListServers(ctx context.Context) ([]store.Server, error)
	GetServer(ctx context.Context, id int64) (store.Server, error)
	CreateServer(ctx context.Context, srv store.Server) (int64, error)
	SetContainerID(ctx context.Context, id int64, containerID string) error
	DeleteServer(ctx context.Context, id int64) error
	ReplaceContainer(ctx context.Context, id int64, containerID string, settings map[string]string, limits store.Limits) error
}

// containers is what Servers needs from Docker.
type containers interface {
	ContainerState(ctx context.Context, id string) (string, error)
	StartContainer(ctx context.Context, id string) error
	StopContainer(ctx context.Context, id string) error
	CreateContainer(ctx context.Context, spec docker.ContainerSpec) (string, error)
	RemoveContainer(ctx context.Context, id string) error
	RemoveVolume(ctx context.Context, name string) error
	ManagedContainers(ctx context.Context) ([]docker.ManagedContainer, error)
	LogLines(ctx context.Context, id string, tail int) (<-chan string, error)
	Exec(ctx context.Context, id string, cmd []string) (string, error)
	WatchStats(ctx context.Context, id string) (<-chan docker.Stats, error)
	MachineSize(ctx context.Context) (cores int, memoryMB int64, err error)
	PublishedPorts(ctx context.Context) ([]docker.PortBinding, error)
}

type Servers struct {
	store    serverStore
	docker   containers
	audit    recorder
	modsRoot string // host folder holding one mods folder per server
}

// NewServers returns a Servers service backed by s and d.
func NewServers(s serverStore, d containers) *Servers {
	return &Servers{store: s, docker: d, audit: nopRecorder{}}
}

// WithAudit records every change to a server in r.
func (s *Servers) WithAudit(r recorder) *Servers {
	s.audit = r
	return s
}

// WithModsRoot turns on the mods manager, keeping each server's mod files
// in a folder under dir. dir must be an absolute path, because Docker
// mounts it into containers.
func (s *Servers) WithModsRoot(dir string) *Servers {
	s.modsRoot = dir
	return s
}

// List returns every server with its live status. If Docker can't be
// reached, servers are still listed, with StatusUnknown.
func (s *Servers) List(ctx context.Context) ([]Server, error) {
	if _, err := requirePermission(ctx, PermServerView); err != nil {
		return nil, err
	}

	rows, err := s.store.ListServers(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]Server, 0, len(rows))
	for _, r := range rows {
		out = append(out, s.withStatus(ctx, r))
	}

	return out, nil
}

// Start starts a server's container and returns the server's new state.
func (s *Servers) Start(ctx context.Context, id int64) (Server, error) {
	return s.act(ctx, id, ActionServerStart, s.docker.StartContainer)
}

// Stop stops a server's container and returns the server's new state.
// It can take up to 30 seconds while the game saves and shuts down.
func (s *Servers) Stop(ctx context.Context, id int64) (Server, error) {
	return s.act(ctx, id, ActionServerStop, s.docker.StopContainer)
}

// act runs one Docker action (start or stop) on server id and records it
// as what. Passing the method as a value avoids writing the same checks
// twice.
func (s *Servers) act(ctx context.Context, id int64, what Action, action func(context.Context, string) error) (Server, error) {
	if _, err := requirePermission(ctx, PermServerControl); err != nil {
		return Server{}, err
	}

	r, err := s.store.GetServer(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return Server{}, ErrServerNotFound
	}
	if err != nil {
		return Server{}, err
	}
	if r.ContainerID == "" {
		return Server{}, ErrNoContainer
	}

	if err := action(ctx, r.ContainerID); err != nil {
		if errors.Is(err, docker.ErrNotFound) {
			return Server{}, fmt.Errorf("%s: %w", r.Name, ErrContainerMissing)
		}
		return Server{}, err
	}
	s.audit.Record(ctx, Entry{Action: what, Target: r.Name})

	return s.withStatus(ctx, r), nil
}

// withStatus converts a store row and asks Docker for its live status.
func (s *Servers) withStatus(ctx context.Context, r store.Server) Server {
	srv := Server{
		ID:        r.ID,
		Name:      r.Name,
		Game:      r.Game,
		Status:    StatusNotCreated,
		Limits:    r.Limits,
		CreatedAt: r.CreatedAt,
	}

	for _, p := range r.Ports {
		srv.Ports = append(srv.Ports, Port(p)) // same fields, so a direct conversion works
	}

	if tmpl, err := games.Get(r.Game); err == nil {
		srv.Settings = tmpl.Public(r.Settings)
	} else {
		srv.Settings = map[string]string{} // template removed: show nothing
	}

	if r.ContainerID == "" {
		return srv
	}

	state, err := s.docker.ContainerState(ctx, r.ContainerID)
	switch {
	case errors.Is(err, docker.ErrNotFound):
		srv.Status = StatusMissing
	case err != nil:
		srv.Status = StatusUnknown
	default:
		srv.Status = statusFromDocker(state)
	}

	return srv
}
