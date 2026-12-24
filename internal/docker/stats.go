package docker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

// Stats is how much of the machine one container is using.
type Stats struct {
	At time.Time

	// CPUCores is how many cores are busy: 0.5 is half a core, 2 is two
	// full ones.
	CPUCores   float64
	MemoryUsed uint64 // bytes, not counting file cache

	// MemoryLimit is the most it may use, 0 without a limit. Only
	// WatchStats sets it.
	MemoryLimit uint64

	// Bytes per second since the sample before.
	NetReceived float64
	NetSent     float64
	DiskRead    float64
	DiskWritten float64
}

// WatchStats streams a container's stats, about one per second. The first
// arrives after a second or two, because it takes two readings to know a
// speed. The channel closes when ctx is cancelled, the container stops, or
// the stream fails.
func (c *Client) WatchStats(ctx context.Context, id string) (<-chan Stats, error) {
	limit, err := c.memoryLimit(ctx, id)
	if err != nil {
		return nil, err
	}

	res, err := c.api.ContainerStats(ctx, id, client.ContainerStatsOptions{Stream: true})
	if err != nil {
		return nil, wrap("stats", id, err)
	}

	out := make(chan Stats)

	go func() {
		defer close(out)
		defer res.Body.Close()

		// A cancelled ctx is the normal way out. Anything else is worth a
		// log line, since there's no caller left to return it to.
		if err := streamStats(ctx, res.Body, limit, out); err != nil && ctx.Err() == nil {
			slog.Warn("stats stream ended early", "container", id, "err", err)
		}
	}()
	return out, nil
}

// memoryLimit returns the limit the container was created with. The stats
// have one too, but without a limit that's the machine's whole memory,
// which not everyone may see.
func (c *Client) memoryLimit(ctx context.Context, id string) (uint64, error) {
	res, err := c.api.ContainerInspect(ctx, id, client.ContainerInspectOptions{})
	if err != nil {
		return 0, wrap("inspect", id, err)
	}
	if res.Container.HostConfig == nil {
		return 0, nil
	}
	return uint64(max(res.Container.HostConfig.Memory, 0)), nil
}

// streamStats reads Docker's readings from r, one JSON object after
// another, and sends the difference between each two to out. It returns
// nil when the stream ends or the container stops.
func streamStats(ctx context.Context, r io.Reader, limit uint64, out chan<- Stats) error {
	dec := json.NewDecoder(r)
	var before container.StatsResponse

	for {
		// A new variable each time: Decode leaves fields that are missing
		// from the JSON as they were, so reusing one would mix readings.
		var now container.StatsResponse

		if err := dec.Decode(&now); errors.Is(err, io.EOF) {
			return nil
		} else if err != nil {
			return fmt.Errorf("decode stats: %w", err)
		}

		// Docker keeps sending readings for a stopped container, but they
		// are empty and have no time.
		if now.Read.IsZero() {
			return nil
		}

		if !before.Read.IsZero() && now.Read.After(before.Read) {
			stats := statsBetween(before, now)
			stats.MemoryLimit = limit
			select {
			case out <- stats:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		before = now
	}
}

// statsBetween turns two readings into one Stats. Docker's counters only
// ever go up, so a speed is the difference divided by the time between.
func statsBetween(before, now container.StatsResponse) Stats {
	secs := now.Read.Sub(before.Read).Seconds()

	rate := func(a, b uint64) float64 {
		if b < a {
			return 0 // the container restarted, so its counters did too
		}
		return float64(b-a) / secs
	}

	received0, sent0 := networkTotals(before.Networks)
	received1, sent1 := networkTotals(now.Networks)

	read0, written0 := diskTotals(before.BlkioStats)
	read1, written1 := diskTotals(now.BlkioStats)

	// CPU time is in nanoseconds: one busy core uses a second per second.
	cpu := rate(before.CPUStats.CPUUsage.TotalUsage, now.CPUStats.CPUUsage.TotalUsage)

	return Stats{
		At:          now.Read,
		CPUCores:    cpu / float64(time.Second),
		MemoryUsed:  memoryUsed(now.MemoryStats),
		NetReceived: rate(received0, received1),
		NetSent:     rate(sent0, sent1),
		DiskRead:    rate(read0, read1),
		DiskWritten: rate(written0, written1),
	}
}

// memoryUsed leaves out cached files, like the docker stats command does.
// Linux gives that memory back when a program needs it, so counting it
// would make every server look full.
func memoryUsed(m container.MemoryStats) uint64 {
	cache, ok := m.Stats["inactive_file"] // cgroup v2, any recent Linux
	if !ok {
		cache = m.Stats["total_inactive_file"]
	}
	return m.Usage - min(cache, m.Usage)
}

// networkTotals adds up all of a container's network interfaces.
func networkTotals(networks map[string]container.NetworkStats) (received, sent uint64) {
	for _, n := range networks {
		received += n.RxBytes
		sent += n.TxBytes
	}
	return received, sent
}

// diskTotals adds up the bytes read and written on every disk.
func diskTotals(b container.BlkioStats) (read, written uint64) {
	for _, e := range b.IoServiceBytesRecursive {
		switch strings.ToLower(e.Op) { // "Read" in cgroup v1, "read" in v2
		case "read":
			read += e.Value
		case "write":
			written += e.Value
		}
	}
	return read, written
}
