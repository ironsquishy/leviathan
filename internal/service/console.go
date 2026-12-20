package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/ironsquishy/leviathan/internal/docker"
	"github.com/ironsquishy/leviathan/internal/games"
	"github.com/ironsquishy/leviathan/internal/store"
)

const (
	// defaultTail and maxTail bound how much history a console starts with.
	defaultTail = 200
	maxTail     = 1000

	// maxCommandLen keeps console commands to one sensible line.
	maxCommandLen = 256

	// commandTimeout bounds one console command.
	commandTimeout = 15 * time.Second
)

var (
	// ErrNoConsole means the server's game has logs but no console commands.
	ErrNoConsole = errors.New("this game has no console commands")

	// ErrNotRunning means the server must be started first.
	ErrNotRunning = errors.New("server is not running")

	// ErrInvalidCommand is returned for an empty, multi-line or overlong command.
	ErrInvalidCommand = errors.New("command must be one line of 1-256 characters")
)

// Logs streams a server's console output: its last tail lines, then new
// lines as they appear. tail <= 0 means the default. The channel closes
// when ctx is cancelled (the browser disconnects) or the server stops.
func (s *Servers) Logs(ctx context.Context, id int64, tail int) (<-chan string, error) {
	r, err := s.serverWithContainer(ctx, id, PermServerView)
	if err != nil {
		return nil, err
	}

	if tail <= 0 {
		tail = defaultTail
	}

	tail = min(tail, maxTail)

	lines, err := s.docker.LogLines(ctx, r.ContainerID, tail)
	if errors.Is(err, docker.ErrNotFound) {
		return nil, fmt.Errorf("%s: %w", r.Name, ErrContainerMissing)
	}
	return lines, err
}

// SendCommand runs one console command, such as "say hello", on a running
// server and returns what it printed.
func (s *Servers) SendCommand(ctx context.Context, id int64, command string) (string, error) {
	command = strings.TrimSpace(command)
	if command == "" || len(command) > maxCommandLen || strings.ContainsAny(command, "\r\n") {
		return "", ErrInvalidCommand
	}

	r, err := s.serverWithContainer(ctx, id, PermServerConsole)
	if err != nil {
		return "", err
	}

	tmpl, err := games.Get(r.Game)
	if err != nil {
		return "", err
	}
	if len(tmpl.Console) == 0 {
		return "", ErrNoConsole
	}

	state, err := s.docker.ContainerState(ctx, r.ContainerID)
	if errors.Is(err, docker.ErrNotFound) {
		return "", fmt.Errorf("%s: %w", r.Name, ErrContainerMissing)
	}
	if err != nil {
		return "", err
	}
	if statusFromDocker(state) != StatusRunning {
		return "", ErrNotRunning
	}

	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()

	// Copy before appending, so the template's slice is never changed.
	cmd := append(slices.Clone(tmpl.Console), command)
	out, err := s.docker.Exec(ctx, r.ContainerID, cmd)
	// Recorded even if the command failed in the game: it was still sent.
	s.audit.Record(ctx, Entry{Action: ActionServerCommand, Target: r.Name, Detail: command})
	return out, err
}

// serverWithContainer checks the user has permission p, loads the server
// and checks it has a container.
func (s *Servers) serverWithContainer(ctx context.Context, id int64, p Permission) (store.Server, error) {
	if _, err := requirePermission(ctx, p); err != nil {
		return store.Server{}, err
	}

	r, err := s.store.GetServer(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return store.Server{}, ErrServerNotFound
	}
	if err != nil {
		return store.Server{}, err
	}
	if r.ContainerID == "" {
		return store.Server{}, ErrNoContainer
	}
	return r, nil
}
