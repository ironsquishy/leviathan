package docker

import (
	"context"
	"errors"
	"fmt"

	"github.com/containerd/errdefs"
	"github.com/moby/moby/client"
)

// ErrNotFound means Docker has no container with that ID.
var ErrNotFound = errors.New("container not found")

// stopTimeoutSeconds is how long a game server gets to save and shut down
// after SIGTERM before Docker kills it.
const stopTimeoutSeconds = 30

// ContainerState returns Docker's state for a container: "created",
// "running", "paused", "restarting", "removing", "exited" or "dead".
// It returns ErrNotFound if the container doesn't exist.
func (c *Client) ContainerState(ctx context.Context, id string) (string, error) {
	res, err := c.api.ContainerInspect(ctx, id, client.ContainerInspectOptions{})
	if err != nil {
		return "", wrap("inspect", id, err)
	}
	if res.Container.State == nil {
		return "", fmt.Errorf("inspect %s: no state in response", id)
	}

	return string(res.Container.State.Status), nil
}

// StartContainer starts a container. Starting a running one is not an error.
func (c *Client) StartContainer(ctx context.Context, id string) error {
	if _, err := c.api.ContainerStart(ctx, id, client.ContainerStartOptions{}); err != nil {
		return wrap("start", id, err)
	}

	return nil
}

// StopContainer asks a container to stop (SIGTERM), and kills it after
// stopTimeoutSeconds. Stopping a stopped one is not an error.
func (c *Client) StopContainer(ctx context.Context, id string) error {
	timeout := stopTimeoutSeconds

	if _, err := c.api.ContainerStop(ctx, id, client.ContainerStopOptions{Timeout: &timeout}); err != nil {
		return wrap("stop", id, err)
	}

	return nil
}

// wrap adds context to a Docker error and turns "no such container" into
// ErrNotFound, so callers never need to know the SDK's error types.
func wrap(op, id string, err error) error {
	if errdefs.IsNotFound(err) {
		return fmt.Errorf("%s %s: %w", op, id, ErrNotFound)
	}

	return fmt.Errorf("%s %s: %w", op, id, err)
}
