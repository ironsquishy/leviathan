package docker

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/moby/moby/api/types/container"
)

// Three readings, two seconds apart, as Docker sends them.
const (
	reading1 = `{"read":"2026-12-23T09:00:00Z","cpu_stats":{"cpu_usage":{"total_usage":1000000000}},
		"memory_stats":{"usage":3000,"stats":{"inactive_file":1000}},
		"networks":{"eth0":{"rx_bytes":100,"tx_bytes":10},"eth1":{"rx_bytes":100,"tx_bytes":10}},
		"blkio_stats":{"io_service_bytes_recursive":[{"op":"read","value":500},{"op":"write","value":50}]}}`
	reading2 = `{"read":"2026-12-23T09:00:02Z","cpu_stats":{"cpu_usage":{"total_usage":4000000000}},
		"memory_stats":{"usage":5000,"stats":{"inactive_file":1000}},
		"networks":{"eth0":{"rx_bytes":300,"tx_bytes":30},"eth1":{"rx_bytes":300,"tx_bytes":10}},
		"blkio_stats":{"io_service_bytes_recursive":[{"op":"read","value":700},{"op":"write","value":50}]}}`
	reading3 = `{"read":"2026-12-23T09:00:04Z","cpu_stats":{"cpu_usage":{"total_usage":4000000000}}}`

	// What Docker sends once the container has stopped.
	stopped = `{"id":"abc","name":"/mc","read":"0001-01-01T00:00:00Z"}`
)

// runStats feeds input to streamStats and returns everything it sends.
func runStats(t *testing.T, input string) ([]Stats, error) {
	t.Helper()
	out := make(chan Stats, 10) // room for all of them, so nothing waits
	err := streamStats(context.Background(), strings.NewReader(input), 8000, out)
	close(out)

	var got []Stats
	for s := range out {
		got = append(got, s)
	}
	return got, err
}

func TestStreamStats(t *testing.T) {
	got, err := runStats(t, reading1+"\n"+reading2+"\n"+reading3)
	if err != nil {
		t.Fatalf("streamStats: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d stats from 3 readings, want 2", len(got))
	}

	want := Stats{
		At:          time.Date(2026, 12, 23, 9, 0, 2, 0, time.UTC),
		CPUCores:    1.5, // 3 seconds of CPU time in 2 seconds
		MemoryUsed:  4000,
		MemoryLimit: 8000,
		NetReceived: 200, // both interfaces
		NetSent:     10,
		DiskRead:    100,
	}
	if got[0] != want {
		t.Errorf("got  %+v\nwant %+v", got[0], want)
	}

	// Reading 3 has no network or disk numbers. They count as 0, not as
	// what reading 2 had, and never as a negative speed.
	if s := got[1]; s.CPUCores != 0 || s.MemoryUsed != 0 || s.NetReceived != 0 || s.DiskRead != 0 {
		t.Errorf("last = %+v, want zeros", s)
	}
}

func TestStreamStatsEnds(t *testing.T) {
	// The container stopped: end, instead of sending zeros forever.
	got, err := runStats(t, reading1+reading2+stopped+reading3)
	if err != nil || len(got) != 1 {
		t.Errorf("stopped container: %d stats, %v; want 1 and no error", len(got), err)
	}

	if _, err := runStats(t, reading1+`{"read":`); err == nil {
		t.Error("a broken stream gave no error")
	}

	// Nobody reads out, so only the cancelled ctx can end this.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err = streamStats(ctx, strings.NewReader(reading1+reading2), 0, make(chan Stats))
	if !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled: err = %v, want context.Canceled", err)
	}
}

func TestMemoryUsed(t *testing.T) {
	tests := []struct {
		name string
		in   container.MemoryStats
		want uint64
	}{
		{"cgroup v2", container.MemoryStats{Usage: 100, Stats: map[string]uint64{"inactive_file": 30}}, 70},
		{"cgroup v1", container.MemoryStats{Usage: 100, Stats: map[string]uint64{"total_inactive_file": 40}}, 60},
		{"no cache numbers", container.MemoryStats{Usage: 100}, 100},
		{"more cache than usage", container.MemoryStats{Usage: 100, Stats: map[string]uint64{"inactive_file": 130}}, 0},
	}
	for _, tc := range tests {
		if got := memoryUsed(tc.in); got != tc.want {
			t.Errorf("%s: %d, want %d", tc.name, got, tc.want)
		}
	}
}
