package service

import (
	"context"
	"errors"
	"testing"

	"github.com/ironsquishy/leviathan/internal/docker"
)

// Stub so fakeDocker (servers_test.go) still satisfies containers.
func (*fakeDocker) WatchStats(context.Context, string) (<-chan docker.Stats, error) {
	return nil, errNotUsed
}

// WatchStats sends two samples and then ends, like a server that stops.
func (d *consoleDocker) WatchStats(ctx context.Context, id string) (<-chan docker.Stats, error) {
	if _, ok := d.states[id]; !ok {
		return nil, docker.ErrNotFound
	}
	ch := make(chan docker.Stats, 2)
	ch <- docker.Stats{CPUCores: 0.5}
	ch <- docker.Stats{CPUCores: 1.5}
	close(ch)
	return ch, nil
}

func TestServerStats(t *testing.T) {
	svc, d := newConsoleTest(t)
	d.states["cid-leviathan-mc"] = "running"

	stats, err := svc.Stats(loggedIn(), 1)
	if err != nil {
		t.Fatalf("Stats: %v", err)
	}
	var got []float64
	for s := range stats {
		got = append(got, s.CPUCores)
	}
	if len(got) != 2 || got[0] != 0.5 || got[1] != 1.5 {
		t.Errorf("got %v, want [0.5 1.5]", got)
	}

	if _, err := svc.Stats(context.Background(), 1); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("not logged in: err = %v", err)
	}
	if _, err := svc.Stats(loggedIn(), 99); !errors.Is(err, ErrServerNotFound) {
		t.Errorf("unknown server: err = %v", err)
	}

	d.states["cid-leviathan-mc"] = "exited"
	if _, err := svc.Stats(loggedIn(), 1); !errors.Is(err, ErrNotRunning) {
		t.Errorf("stopped server: err = %v, want ErrNotRunning", err)
	}
	delete(d.states, "cid-leviathan-mc")
	if _, err := svc.Stats(loggedIn(), 1); !errors.Is(err, ErrContainerMissing) {
		t.Errorf("missing container: err = %v, want ErrContainerMissing", err)
	}
}
