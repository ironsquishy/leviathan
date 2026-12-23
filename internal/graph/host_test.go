package graph

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/99designs/gqlgen/client"
	"github.com/ironsquishy/leviathan/internal/hoststats"
	"github.com/ironsquishy/leviathan/internal/service"
)

// fakeHost satisfies hostService with a fixed list of samples.
type fakeHost struct {
	samples []hoststats.Sample
	err     error
}

func (f fakeHost) Stats(context.Context) (hoststats.Sample, error) {
	if f.err != nil {
		return hoststats.Sample{}, f.err
	}
	return f.samples[len(f.samples)-1], nil
}

func (f fakeHost) History(context.Context) ([]hoststats.Sample, error) { return f.samples, f.err }

func (f fakeHost) Watch(context.Context) (<-chan hoststats.Sample, error) {
	ch := make(chan hoststats.Sample, len(f.samples))
	for _, s := range f.samples {
		ch <- s
	}
	close(ch)
	return ch, f.err
}

func TestHostStats(t *testing.T) {
	host := fakeHost{samples: []hoststats.Sample{
		{CPUPercent: 10},
		{
			At: time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC), CPUPercent: 42.5, CPUCount: 8,
			MemoryTotal: 64 << 30, // 64 GiB: far too big for a GraphQL Int
			Uptime:      time.Hour,
		},
	}}
	h := NewHandler(&Resolver{Host: host}, Options{})

	tests := []struct{ query, want string }{
		{`{ hostStats { at cpuPercent cpuCount uptimeSeconds } }`,
			`{"hostStats":{"at":"2026-12-22T09:00:00Z","cpuPercent":42.5,"cpuCount":8,"uptimeSeconds":3600}}`},
		{`{ hostHistory { cpuPercent } }`, `{"hostHistory":[{"cpuPercent":10},{"cpuPercent":42.5}]}`},
	}
	for _, tc := range tests {
		if resp := do(t, context.Background(), h, tc.query); len(resp.Errors) > 0 || string(resp.Data) != tc.want {
			t.Errorf("%s\n got %s %+v\nwant %s", tc.query, resp.Data, resp.Errors, tc.want)
		}
	}

	// The live version, over a WebSocket like a browser.
	sub := client.New(h).Websocket(`subscription { hostStats { cpuPercent memoryTotal } }`)
	defer sub.Close()
	for i, want := range host.samples {
		var resp struct {
			HostStats struct{ CPUPercent, MemoryTotal float64 }
		}
		if err := sub.Next(&resp); err != nil {
			t.Fatalf("Next: %v", err)
		}
		if resp.HostStats.CPUPercent != want.CPUPercent || resp.HostStats.MemoryTotal != float64(want.MemoryTotal) {
			t.Errorf("event %d = %+v, want %+v", i, resp.HostStats, want)
		}
	}
}

func TestHostStatsError(t *testing.T) {
	h := NewHandler(&Resolver{Host: fakeHost{err: service.ErrNoHostStats}}, Options{})
	for _, query := range []string{`{ hostStats { cpuCount } }`, `{ hostHistory { cpuCount } }`} {
		resp := do(t, context.Background(), h, query)
		if len(resp.Errors) == 0 || !strings.Contains(resp.Errors[0].Message, "no host stats yet") {
			t.Errorf("%s: errors = %+v", query, resp.Errors)
		}
	}
}
