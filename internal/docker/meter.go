package docker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

// Meter measures what containers used since the last time it was asked.
// Docker's counters only go up, so two readings a minute apart give the
// exact average of that minute, without watching in between. Use a Meter
// from one goroutine only.
type Meter struct {
	read   func(ctx context.Context, id string) (container.StatsResponse, error)
	before map[string]container.StatsResponse // the last reading, by container ID
}

// NewMeter returns a Meter that reads from c.
func NewMeter(c *Client) *Meter {
	return &Meter{read: c.readStats}
}

// Read returns the average use of each container since the last Read.
// Memory is the use right now. Containers that are stopped, gone, or
// seen for the first time are left out. When some fail, the others are
// still returned, together with the error.
func (m *Meter) Read(ctx context.Context, ids []string) (map[string]Stats, error) {
	var (
		stats = make(map[string]Stats)
		next  = make(map[string]container.StatsResponse)
		errs  []error
	)

	for _, id := range ids {
		now, err := m.read(ctx, id)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if now.Read.IsZero() {
			continue // stopped: Docker answers, but with nothing in it
		}

		if before, ok := m.before[id]; ok && now.Read.After(before.Read) {
			stats[id] = statsBetween(before, now)
		}
		next[id] = now
	}

	// A new map each time, so containers that are gone don't pile up.
	m.before = next
	return stats, errors.Join(errs...)
}

// readStats takes one reading of a container and returns at once.
func (c *Client) readStats(ctx context.Context, id string) (container.StatsResponse, error) {
	var now container.StatsResponse

	res, err := c.api.ContainerStats(ctx, id, client.ContainerStatsOptions{})
	if err != nil {
		return now, wrap("stats", id, err)
	}
	defer res.Body.Close()

	if err := json.NewDecoder(res.Body).Decode(&now); err != nil {
		return now, fmt.Errorf("decode stats: %w", err)
	}

	return now, nil
}
