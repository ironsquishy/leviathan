package docker

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/moby/moby/client"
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

// TestCreateContainerLive creates, inspects and removes a real container.
// It needs Docker and an image that is already on the machine, so it
// never downloads anything:
//
//	LEVIATHAN_TEST_IMAGE=alpine go test -run CreateContainerLive ./internal/docker
func TestCreateContainerLive(t *testing.T) {
	image := os.Getenv("LEVIATHAN_TEST_IMAGE")
	if image == "" {
		t.Skip("set LEVIATHAN_TEST_IMAGE to an image you already have")
	}

	c, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer c.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := c.PingContext(ctx); err != nil {
		t.Skipf("docker not running: %v", err)
	}

	const volume = "leviathan-test-volume"
	id, err := c.CreateContainer(ctx, ContainerSpec{
		Name:    "leviathan-test-create",
		Image:   image,
		Env:     []string{"HELLO=world"},
		Ports:   []PortBinding{{HostPort: 0, ContainerPort: 9999, Protocol: "tcp"}}, // 0 = any free port
		Volumes: map[string]string{volume: "/leviathan-test"},
		Labels:  map[string]string{LabelServerID: "test"},
	})
	if err != nil {
		t.Fatalf("CreateContainer: %v", err)
	}
	t.Cleanup(func() {
		_ = c.RemoveContainer(context.Background(), id)
		_ = c.RemoveVolume(context.Background(), volume)
	})

	if state, err := c.ContainerState(ctx, id); err != nil || state != "created" {
		t.Fatalf("ContainerState = %q, %v; want created", state, err)
	}
	res, err := c.api.ContainerInspect(ctx, id, client.ContainerInspectOptions{})
	if err != nil {
		t.Fatalf("inspect: %v", err)
	}
	if res.Container.Config.Labels[LabelManaged] != "true" {
		t.Fatalf("labels = %v, want %s=true", res.Container.Config.Labels, LabelManaged)
	}

	managed, err := c.ManagedContainers(ctx)
	if err != nil {
		t.Fatalf("ManagedContainers: %v", err)
	}
	found := false
	for _, m := range managed {
		if m.ID == id {
			found = m.Name == "leviathan-test-create" && m.ServerID == "test"
		}
	}
	if !found {
		t.Fatalf("ManagedContainers = %+v, want leviathan-test-create with server ID test", managed)
	}

	if err := c.RemoveContainer(ctx, id); err != nil {
		t.Fatalf("RemoveContainer: %v", err)
	}
	if err := c.RemoveContainer(ctx, id); err != nil {
		t.Fatalf("second RemoveContainer should be a no-op, got %v", err)
	}

	// The volume outlives the container until it's removed on purpose.
	if err := c.RemoveVolume(ctx, volume); err != nil {
		t.Fatalf("RemoveVolume: %v", err)
	}

	if err := c.RemoveVolume(ctx, volume); err != nil {
		t.Fatalf("second RemoveVolume should be a no-op, got %v", err)
	}
}
