// Package docker is Leviathan's connection to the Docker Engine, which
// runs each game server as a container. The rest of the app uses this
// package's methods and never the Docker SDK directly.
package docker

import (
	"context"
	"fmt"

	"github.com/moby/moby/client"
)

// Client talks to the Docker Engine API.
type Client struct {
	api *client.Client // private: callers only see the methods below
}

// New returns a Client configured from the environment: DOCKER_HOST if
// set, otherwise the default socket /var/run/docker.sock. Like sql.Open,
// it doesn't connect yet; call PingContext to check Docker is reachable.
func New() (*Client, error) {
	api, err := client.New(client.FromEnv)
	if err != nil {
		return nil, fmt.Errorf("docker client: %w", err)
	}

	return &Client{api: api}, nil
}

// PingContext reports whether the Docker Engine is reachable. Its name
// and signature match the database's, so both satisfy the same interface.
func (c *Client) PingContext(ctx context.Context) error {
	if _, err := c.api.Ping(ctx, client.PingOptions{}); err != nil {
		return fmt.Errorf("docker ping: %w", err)
	}

	return nil
}

// Close releases the client's connections.
func (c *Client) Close() error {
	return c.api.Close()
}
