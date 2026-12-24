package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/ironsquishy/leviathan/internal/docker"
	"github.com/ironsquishy/leviathan/internal/hoststats"
	"github.com/ironsquishy/leviathan/internal/store"
)

const (
	// HistoryRetention is how long performance history is kept. Going past
	// 7 days only helps with a longer ChartRange to show it.
	HistoryRetention = 7 * 24 * time.Hour

	historyEvery      = time.Minute // one saved row per source
	historyPruneEvery = time.Hour
)

// ChartRange is how far back a chart goes. Values match the GraphQL enum.
type ChartRange string

const (
	ChartDay  ChartRange = "DAY"
	ChartWeek ChartRange = "WEEK"
)

// chartRanges holds each range's length and the time between its points,
// picked so that a chart gets about 300 points.
var chartRanges = map[ChartRange]struct{ length, step time.Duration }{
	ChartDay:  {24 * time.Hour, 5 * time.Minute},
	ChartWeek: {7 * 24 * time.Hour, 30 * time.Minute},
}

// ErrUnknownRange means a ChartRange that isn't in chartRanges.
var ErrUnknownRange = errors.New("unknown chart range")

// historyStore is what History needs from the database.
type historyStore interface {
	ListServers(ctx context.Context) ([]store.Server, error)
	GetServer(ctx context.Context, id int64) (store.Server, error)
	SaveHistory(ctx context.Context, at time.Time, host *store.HostPoint, servers map[int64]store.ServerPoint) error
	HostHistory(ctx context.Context, from time.Time, step time.Duration) ([]store.HostPoint, error)
	ServerHistory(ctx context.Context, id int64, from time.Time, step time.Duration) ([]store.ServerPoint, error)
	DeleteHistoryBefore(ctx context.Context, t time.Time) error
}

// serverMeter measures containers; docker.Meter is the real one.
type serverMeter interface {
	Read(ctx context.Context, ids []string) (map[string]docker.Stats, error)
}

// History saves how busy the machine and the game servers are, once a
// minute, and reads it back for charts.
type History struct {
	store historyStore
	host  *Host
	meter serverMeter
}

// NewHistory returns a History service. It saves nothing until Run is
// started, and gets the machine's numbers from host, which must run too.
func NewHistory(s historyStore, host *Host, m serverMeter) *History {
	return &History{store: s, host: host, meter: m}
}

// Run saves one row per minute and deletes old ones, until ctx ends.
func (h *History) Run(ctx context.Context) {
	save := time.NewTicker(historyEvery)
	defer save.Stop()

	prune := time.NewTicker(historyPruneEvery)
	defer prune.Stop()

	last := time.Now()
	h.prune(ctx, last)
	failing := false

	for {
		select {
		case <-ctx.Done():
			return
		case now := <-prune.C:
			h.prune(ctx, now)
		case now := <-save.C:
			err := h.save(ctx, last, now)
			last = now

			// Log when it starts to fail and when it works again, not
			// every minute in between.
			switch {
			case ctx.Err() != nil:
				return
			case err != nil && !failing:
				slog.WarnContext(ctx, "performance history has gaps", "err", err)
			case err == nil && failing:
				slog.InfoContext(ctx, "performance history is complete again")
			}

			failing = err != nil
		}
	}

}

// save stores the averages of the time between from and now. When the
// servers can't be measured, the machine is still saved.
func (h *History) save(ctx context.Context, from, now time.Time) error {
	servers, serversErr := h.measureServers(ctx)

	saveErr := h.store.SaveHistory(ctx, now, hostAverage(h.host.since(from)), servers)

	return errors.Join(serversErr, saveErr)
}

// measureServers returns what each running server used since the last
// call, by server id.
func (h *History) measureServers(ctx context.Context) (map[int64]store.ServerPoint, error) {
	// A Docker that hangs may cost us this minute, but not the next ones.
	ctx, cancel := context.WithTimeout(ctx, historyEvery/2)
	defer cancel()

	servers, err := h.store.ListServers(ctx)
	if err != nil {
		return nil, err
	}

	var ids []string
	for _, s := range servers {
		if s.ContainerID != "" {
			ids = append(ids, s.ContainerID)
		}
	}

	// Read can return both: stats for some servers, an error for others.
	stats, err := h.meter.Read(ctx, ids)

	points := make(map[int64]store.ServerPoint, len(stats))
	for _, s := range servers {
		if st, ok := stats[s.ContainerID]; ok {
			points[s.ID] = store.ServerPoint{
				CPUCores:    st.CPUCores,
				MemoryUsed:  float64(st.MemoryUsed),
				NetReceived: st.NetReceived,
				NetSent:     st.NetSent,
				DiskRead:    st.DiskRead,
				DiskWritten: st.DiskWritten,
			}
		}
	}

	return points, err
}

// prune deletes everything older than HistoryRetention.
func (h *History) prune(ctx context.Context, now time.Time) {
	if err := h.store.DeleteHistoryBefore(ctx, now.Add(-HistoryRetention)); err != nil && ctx.Err() == nil {
		slog.WarnContext(ctx, "performance history clean-up failed", "err", err)
	}
}

// Host returns the machine's history, oldest first. Needs host.view.
func (h *History) Host(ctx context.Context, r ChartRange) ([]store.HostPoint, error) {
	if _, err := requirePermission(ctx, PermHostView); err != nil {
		return nil, err
	}

	from, step, err := chartStart(r)
	if err != nil {
		return nil, err
	}

	return h.store.HostHistory(ctx, from, step)
}

// Server returns one game server's history, oldest first. It works for a
// stopped server too. Needs server.view, which every role has.
func (h *History) Server(ctx context.Context, id int64, r ChartRange) ([]store.ServerPoint, error) {
	if _, err := requirePermission(ctx, PermServerView); err != nil {
		return nil, err
	}

	from, step, err := chartStart(r)
	if err != nil {
		return nil, err
	}
	if _, err := h.store.GetServer(ctx, id); errors.Is(err, store.ErrNotFound) {
		return nil, ErrServerNotFound
	} else if err != nil {
		return nil, err
	}
	return h.store.ServerHistory(ctx, id, from, step)
}

// chartStart returns when a chart that ends now begins, and the time
// between its points. The start is rounded down to a whole step, so the
// first point covers as much time as the others.
func chartStart(r ChartRange) (from time.Time, step time.Duration, err error) {
	c, ok := chartRanges[r]
	if !ok {
		return time.Time{}, 0, fmt.Errorf("%q: %w", r, ErrUnknownRange)
	}

	return time.Now().Add(-c.length).Truncate(c.step), c.step, nil
}

// since returns the samples measured after t, oldest first.
func (h *Host) since(t time.Time) []hoststats.Sample {
	h.mu.Lock()
	defer h.mu.Unlock()

	i := slices.IndexFunc(h.samples, func(s hoststats.Sample) bool { return s.At.After(t) })

	if i < 0 {
		return nil
	}

	return slices.Clone(h.samples[i:])
}

// hostAverage turns samples into one point, or nil when there are none.
func hostAverage(samples []hoststats.Sample) *store.HostPoint {
	if len(samples) == 0 {
		return nil
	}

	var p store.HostPoint
	n := float64(len(samples))
	for _, s := range samples {
		p.CPUPercent += s.CPUPercent / n
		p.Load1 += s.Load1 / n
		p.MemoryUsed += float64(s.MemoryUsed) / n
		p.DiskUsed += float64(s.DiskUsed) / n
		p.NetReceived += s.NetReceived / n
		p.NetSent += s.NetSent / n
	}
	return &p
}
