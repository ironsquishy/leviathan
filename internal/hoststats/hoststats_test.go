package hoststats

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/shirou/gopsutil/v4/net"
)

// TestRead reads this machine, so it can only check that values make sense.
func TestRead(t *testing.T) {
	r := NewReader(t.TempDir())
	if _, err := r.Read(context.Background()); err != nil {
		t.Fatalf("Read: %v", err)
	}
	time.Sleep(50 * time.Millisecond)
	s, err := r.Read(context.Background())
	if err != nil {
		t.Fatalf("second Read: %v", err)
	}

	if s.CPUPercent < 0 || s.CPUPercent > 100 || s.CPUCount < 1 {
		t.Errorf("cpu = %v%% of %d cores", s.CPUPercent, s.CPUCount)
	}
	if s.MemoryTotal == 0 || s.MemoryUsed == 0 || s.MemoryUsed > s.MemoryTotal {
		t.Errorf("memory = %d of %d", s.MemoryUsed, s.MemoryTotal)
	}
	if s.DiskTotal == 0 || s.DiskUsed > s.DiskTotal || s.DiskFree > s.DiskTotal {
		t.Errorf("disk = %d used, %d free of %d", s.DiskUsed, s.DiskFree, s.DiskTotal)
	}
	if s.Uptime <= 0 || s.At.IsZero() {
		t.Errorf("uptime = %v, at = %v", s.Uptime, s.At)
	}
}

func TestReadError(t *testing.T) {
	r := NewReader(filepath.Join(t.TempDir(), "missing"))
	if s, err := r.Read(context.Background()); err == nil || s != (Sample{}) {
		t.Fatalf("missing disk path: sample %+v, err = %v", s, err)
	}
}

func TestPhysicalTraffic(t *testing.T) {
	got := physicalTraffic([]net.IOCountersStat{
		{Name: "lo", BytesRecv: 1}, {Name: "docker0", BytesRecv: 1}, {Name: "br-12ab", BytesRecv: 1},
		{Name: "veth9f", BytesRecv: 1}, {Name: "eth0", BytesRecv: 10, BytesSent: 20}, {Name: "wlan0", BytesRecv: 30},
	})
	if len(got) != 2 || got["eth0"] != (traffic{10, 20}) || got["wlan0"] != (traffic{30, 0}) {
		t.Fatalf("got %v, want only eth0 and wlan0", got)
	}
}

func TestRates(t *testing.T) {
	before := map[string]traffic{"eth0": {1000, 500}, "wlan0": {9000, 9000}}
	tests := []struct {
		name          string
		before, after map[string]traffic
		elapsed       time.Duration
		wantReceived  float64
		wantSent      float64
	}{
		{"per second", before, map[string]traffic{"eth0": {6000, 1500}}, 5 * time.Second, 1000, 200},
		{"interfaces add up", before, map[string]traffic{"eth0": {1100, 500}, "wlan0": {9100, 9050}}, time.Second, 200, 50},
		{"new interface is skipped", before, map[string]traffic{"eth0": {1100, 500}, "vpn0": {99999, 99999}}, time.Second, 100, 0},
		{"counter went back", before, map[string]traffic{"eth0": {10, 10}}, time.Second, 0, 0},
		{"first reading", nil, before, time.Second, 0, 0},
		{"no time passed", before, before, 0, 0, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			received, sent := rates(tc.before, tc.after, tc.elapsed)
			if received != tc.wantReceived || sent != tc.wantSent {
				t.Fatalf("got %v, %v; want %v, %v", received, sent, tc.wantReceived, tc.wantSent)
			}
		})
	}
}
