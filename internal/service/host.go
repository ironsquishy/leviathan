package service

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/ironsquishy/leviathan/internal/hoststats"
)

const (
	// hostSampleEvery is how often the machine is measured.
	hostSampleEvery = 5 * time.Second

	// maxHostSamples is how many samples are kept in memory: one hour.
	maxHostSamples = int(time.Hour / hostSampleEvery)
)

// ErrNoHostStats means nothing has been measured yet.
var ErrNoHostStats = errors.New("no host stats yet, try again in a few seconds")

// hostReader measures the machine; hoststats.Reader is the real one.
type hostReader interface {
	Read(ctx context.Context) (hoststats.Sample, error)
}

// Host shows how busy the machine is. One goroutine (Run) measures it for
// everyone, so ten open dashboards cost the same as one.
type Host struct {
	reader  hostReader
	mu      sync.Mutex // guards the fields below
	samples []hoststats.Sample
	changed chan struct{} // closed, then replaced, when a sample arrives
}

// NewHost returns a Host service. It has no data until Run is started.
func NewHost(r hostReader) *Host {
	return &Host{reader: r, changed: make(chan struct{})}
}

// Run measures the machine every few seconds until ctx ends.
func (h *Host) Run(ctx context.Context) {
	ticker := time.NewTicker(hostSampleEvery)
	defer ticker.Stop()

	// CPU and network are measured between two reads, so the first read
	// only sets the starting point and its sample is thrown away.
	_, err := h.reader.Read(ctx)
	failing := h.logChange(ctx, false, err)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}

		s, err := h.reader.Read(ctx)
		failing = h.logChange(ctx, failing, err)
		if err == nil {
			h.add(s)
		}
	}
}

// logChange logs when reading starts to fail and when it works again, not
// every 5 seconds in between. It returns whether reading fails now.
func (h *Host) logChange(ctx context.Context, failing bool, err error) bool {
	switch {
	case ctx.Err() != nil:
		// Shutting down; a failed read means nothing.
	case err != nil && !failing:
		slog.WarnContext(ctx, "host stats stopped", "err", err)
	case err == nil && failing:
		slog.InfoContext(ctx, "host stats are back")
	}
	return err != nil
}

// add stores a sample and wakes everyone waiting in Watch.
func (h *Host) add(s hoststats.Sample) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.samples = append(h.samples, s)
	if extra := len(h.samples) - maxHostSamples; extra > 0 {
		h.samples = slices.Delete(h.samples, 0, extra)
	}

	// Closing a channel wakes every goroutine that waits on it, however
	// many there are. The next sample gets a new channel.
	close(h.changed)
	h.changed = make(chan struct{})
}

// latest returns the newest sample, if there is one, and a channel that
// closes when a newer one arrives.
func (h *Host) latest() (s hoststats.Sample, ok bool, changed <-chan struct{}) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if n := len(h.samples); n > 0 {
		s, ok = h.samples[n-1], true
	}

	return s, ok, h.changed
}

// Stats returns the newest sample. Needs host.view.
func (h *Host) Stats(ctx context.Context) (hoststats.Sample, error) {
	if _, err := requirePermission(ctx, PermHostView); err != nil {
		return hoststats.Sample{}, err
	}

	s, ok, _ := h.latest()

	if !ok {
		return hoststats.Sample{}, ErrNoHostStats
	}

	return s, nil
}

// History returns the samples of the last hour, oldest first, so a chart
// isn't empty when it opens. Needs host.view.
func (h *Host) History(ctx context.Context) ([]hoststats.Sample, error) {
	if _, err := requirePermission(ctx, PermHostView); err != nil {
		return nil, err
	}
	h.mu.Lock()
	defer h.mu.Unlock()

	// A copy: Run keeps changing the original after we unlock.
	return slices.Clone(h.samples), nil
}

// Watch sends the newest sample now and each new one as it's measured. The
// channel closes when ctx ends. A slow reader skips samples rather than
// holding up the others. Needs host.view.
func (h *Host) Watch(ctx context.Context) (<-chan hoststats.Sample, error) {
	if _, err := requirePermission(ctx, PermHostView); err != nil {
		return nil, err
	}

	out := make(chan hoststats.Sample)

	go func() {
		defer close(out)
		for {
			s, ok, changed := h.latest()
			if ok {
				select {
				case out <- s:
				case <-ctx.Done():
					return
				}
			}

			select {
			case <-changed:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out, nil
}
