package docker

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestPingFailsWithoutDocker(t *testing.T) {
	// A socket path that can't exist, so no Docker is needed for this test.
	t.Setenv("DOCKER_HOST", "unix://"+filepath.Join(t.TempDir(), "missing.sock"))

	c, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer c.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := c.PingContext(ctx); err == nil {
		t.Fatal("PingContext succeeded with no Docker running")
	}
}

// TestPingLive talks to a real Docker Engine. It is skipped when Docker
// isn't running, so `go test ./...` still passes on any machine.
func TestPingLive(t *testing.T) {
	c, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer c.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := c.PingContext(ctx); err != nil {
		t.Skipf("docker not running: %v", err)
	}
}

// TestMissingContainerLive checks that Docker's "no such container" error
// becomes ErrNotFound. Skipped when Docker isn't running.
func TestMissingContainerLive(t *testing.T) {
	c, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer c.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := c.PingContext(ctx); err != nil {
		t.Skipf("docker not running: %v", err)
	}

	const id = "leviathan-test-container-that-does-not-exist"
	if _, err := c.ContainerState(ctx, id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ContainerState err = %v, want ErrNotFound", err)
	}
	if err := c.StartContainer(ctx, id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("StartContainer err = %v, want ErrNotFound", err)
	}
}
