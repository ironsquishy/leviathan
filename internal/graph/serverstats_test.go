package graph

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/99designs/gqlgen/client"
	"github.com/ironsquishy/leviathan/internal/docker"
	"github.com/ironsquishy/leviathan/internal/service"
)

func (f fakeServers) Stats(ctx context.Context, id int64) (<-chan docker.Stats, error) {
	if f.gotID != nil {
		*f.gotID = id
	}
	if f.err != nil {
		return nil, f.err
	}
	ch := make(chan docker.Stats, 2)
	ch <- docker.Stats{CPUCores: 0.5, MemoryUsed: 6 << 30} // 6 GiB doesn't fit a GraphQL Int
	ch <- docker.Stats{CPUCores: 1.5, NetSent: 2048, DiskWritten: 4096}
	close(ch)
	return ch, nil
}

func TestServerStatsSubscription(t *testing.T) {
	var gotID int64
	h := NewHandler(&Resolver{Servers: fakeServers{gotID: &gotID}}, Options{})
	sub := client.New(h).Websocket(`subscription { serverStats(id: "7") { cpuCores memoryUsed networkSent diskWritten } }`)
	defer sub.Close()

	type stats struct{ CPUCores, MemoryUsed, NetworkSent, DiskWritten float64 }
	for _, want := range []stats{{0.5, 6 << 30, 0, 0}, {1.5, 0, 2048, 4096}} {
		var resp struct{ ServerStats stats }
		if err := sub.Next(&resp); err != nil {
			t.Fatalf("Next: %v", err)
		}
		if resp.ServerStats != want {
			t.Errorf("got %+v, want %+v", resp.ServerStats, want)
		}
	}
	if gotID != 7 {
		t.Errorf("service got id %d, want 7", gotID)
	}
}

func TestServerStatsError(t *testing.T) {
	h := NewHandler(&Resolver{Servers: fakeServers{err: service.ErrNotRunning}}, Options{})
	sub := client.New(h).Websocket(`subscription { serverStats(id: "7") { cpuCores } }`)
	defer sub.Close()

	var resp any
	if err := sub.Next(&resp); err == nil || !strings.Contains(err.Error(), "not running") {
		t.Errorf("err = %v, want it to say the server is not running", err)
	}
}

func TestMapStream(t *testing.T) {
	in := make(chan int, 2)
	in <- 1
	in <- 2
	close(in)

	var got []string
	for s := range mapStream(context.Background(), in, func(n int) string { return strings.Repeat("x", n) }) {
		got = append(got, s)
	}
	if strings.Join(got, ",") != "x,xx" {
		t.Errorf("got %q, want x and xx", got)
	}

	// Nobody reads the result, so only a cancelled ctx can end it.
	ctx, cancel := context.WithCancel(context.Background())
	stuck := make(chan int, 1)
	stuck <- 1
	out := mapStream(ctx, stuck, func(n int) int { return n })
	cancel()
	timeout := time.After(5 * time.Second)
	for {
		select {
		case _, open := <-out:
			if !open {
				return
			}
		case <-timeout:
			t.Fatal("the stream didn't end after cancel")
		}
	}
}
