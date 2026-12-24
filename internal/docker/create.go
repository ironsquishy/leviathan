package docker

import (
	"context"
	"fmt"
	"math"
	"os"
	"strconv"

	"github.com/containerd/errdefs"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/mount"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"
)

// LabelManaged marks containers Leviathan created. Leviathan never touches
// containers without it.
const LabelManaged = "leviathan.managed"

// PortBinding publishes ContainerPort on HostPort of the machine.
type PortBinding struct {
	HostPort      int
	ContainerPort int
	Protocol      string // "tcp" or "udp"
}

// ContainerSpec is everything needed to create a game server container.
type ContainerSpec struct {
	Name    string   // container name, e.g. "leviathan-mc"
	Image   string   // e.g. "itzg/minecraft-server"
	Env     []string // "KEY=value" lines
	Ports   []PortBinding
	Volumes map[string]string // Docker volume name -> folder in the container
	Binds   map[string]string // folder on the host -> folder in the container
	Labels  map[string]string // added to LabelManaged

	// The most the container may use. 0 means no limit.
	MemoryMB int64
	CPUCores float64
}

// CreateContainer pulls the image if it isn't on the machine yet, then
// creates (but does not start) the container. It returns the container ID.
// Pulling can take minutes; ctx should allow for that.
func (c *Client) CreateContainer(ctx context.Context, spec ContainerSpec) (string, error) {
	if err := c.ensureImage(ctx, spec.Image); err != nil {
		return "", err
	}

	exposed := network.PortSet{}
	bindings := network.PortMap{}
	for _, p := range spec.Ports {
		port, err := network.ParsePort(fmt.Sprintf("%d/%s", p.ContainerPort, p.Protocol))
		if err != nil {
			return "", fmt.Errorf("port %d/%s: %w", p.ContainerPort, p.Protocol, err)
		}
		exposed[port] = struct{}{}
		bindings[port] = append(bindings[port], network.PortBinding{HostPort: strconv.Itoa(p.HostPort)})
	}

	mounts := make([]mount.Mount, 0, len(spec.Volumes)+len(spec.Binds))
	for name, target := range spec.Volumes {
		// A named volume is created by Docker on first use and survives
		// the container being removed, so saves are kept.
		mounts = append(mounts, mount.Mount{Type: mount.TypeVolume, Source: name, Target: target})
	}
	for source, target := range spec.Binds {
		// Docker refuses to bind a host folder that doesn't exist.
		if err := os.MkdirAll(source, 0o755); err != nil {
			return "", fmt.Errorf("create %s: %w", source, err)
		}
		mounts = append(mounts, mount.Mount{Type: mount.TypeBind, Source: source, Target: target})
	}

	labels := map[string]string{LabelManaged: "true"}
	for k, v := range spec.Labels {
		labels[k] = v
	}

	res, err := c.api.ContainerCreate(ctx, client.ContainerCreateOptions{
		Name: spec.Name,
		Config: &container.Config{
			Image:        spec.Image,
			Env:          spec.Env,
			Labels:       labels,
			ExposedPorts: exposed,
		},
		HostConfig: &container.HostConfig{
			PortBindings: bindings,
			Mounts:       mounts,
			// Come back after a reboot or crash, unless a user stopped it.
			RestartPolicy: container.RestartPolicy{Name: container.RestartPolicyUnlessStopped},
			Resources: container.Resources{
				Memory: spec.MemoryMB << 20, // MB to bytes
				// Memory and swap together. The same number means no swap;
				// otherwise Docker allows as much again on the slow disk.
				MemorySwap: spec.MemoryMB << 20,
				NanoCPUs:   int64(math.Round(spec.CPUCores * 1e9)), // billionths of a core
			},
		},
	})
	if err != nil {
		return "", fmt.Errorf("create container %s: %w", spec.Name, err)
	}
	return res.ID, nil
}

// RemoveContainer force-removes a container. Its named volumes are kept.
// A container that is already gone is not an error.
func (c *Client) RemoveContainer(ctx context.Context, id string) error {
	_, err := c.api.ContainerRemove(ctx, id, client.ContainerRemoveOptions{Force: true})
	if err != nil && !errdefs.IsNotFound(err) {
		return wrap("remove", id, err)
	}
	return nil
}

// MachineSize returns how many CPU cores and how much memory containers
// can use together.
func (c *Client) MachineSize(ctx context.Context) (cores int, memoryMB int64, err error) {
	res, err := c.api.Info(ctx, client.InfoOptions{})
	if err != nil {
		return 0, 0, fmt.Errorf("docker info: %w", err)
	}
	return res.Info.NCPU, res.Info.MemTotal >> 20, nil // bytes to MB
}

// ensureImage pulls image unless it is already on the machine.
func (c *Client) ensureImage(ctx context.Context, image string) error {
	_, err := c.api.ImageInspect(ctx, image)
	if err == nil {
		return nil
	}
	if !errdefs.IsNotFound(err) {
		return fmt.Errorf("inspect image %s: %w", image, err)
	}

	resp, err := c.api.ImagePull(ctx, image, client.ImagePullOptions{})
	if err != nil {
		return fmt.Errorf("pull %s: %w", image, err)
	}

	defer resp.Close()

	// The pull runs while we read its progress stream; Wait reads it to
	// the end and returns any error Docker reported along the way.
	if err := resp.Wait(ctx); err != nil {
		return fmt.Errorf("pull %s: %w", image, err)
	}
	return nil
}
