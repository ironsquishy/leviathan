package docker

import (
	"context"
	"fmt"
	"strings"

	"github.com/containerd/errdefs"
	"github.com/moby/moby/client"
)

// LabelServerID holds the Leviathan server ID on each container it creates.
const LabelServerID = "leviathan.server-id"

// ManagedContainer is a container Leviathan created, found by its label.
type ManagedContainer struct {
	ID       string
	Name     string // without Docker's leading "/"
	ServerID string // value of LabelServerID, "" if missing
}

// ManagedContainers lists every container with LabelManaged, running or
// not. Other containers on the machine are never returned.
func (c *Client) ManagedContainers(ctx context.Context) ([]ManagedContainer, error) {
	res, err := c.api.ContainerList(ctx, client.ContainerListOptions{
		All:     true, // include stopped containers
		Filters: client.Filters{}.Add("label", LabelManaged+"=true"),
	})
	if err != nil {
		return nil, fmt.Errorf("list containers: %w", err)
	}

	out := make([]ManagedContainer, 0, len(res.Items))
	for _, item := range res.Items {
		name := ""
		if len(item.Names) > 0 {
			name = strings.TrimPrefix(item.Names[0], "/")
		}

		out = append(out, ManagedContainer{ID: item.ID, Name: name, ServerID: item.Labels[LabelServerID]})
	}

	return out, nil
}

// RemoveVolume deletes a named volume and everything in it, such as a
// game's saves. A volume that is already gone is not an error.
func (c *Client) RemoveVolume(ctx context.Context, name string) error {
	_, err := c.api.VolumeRemove(ctx, name, client.VolumeRemoveOptions{})
	if err != nil && !errdefs.IsNotFound(err) {
		return fmt.Errorf("remove volume %s: %w", name, err)
	}
	return nil
}
