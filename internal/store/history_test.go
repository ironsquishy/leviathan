package store

import (
	"context"
	"testing"
	"time"
)

func TestHistory(t *testing.T) {
	s, _ := openTestStore(t)
	ctx := context.Background()

	id, err := s.CreateServer(ctx, Server{Name: "mc", Game: "minecraft"})
	if err != nil {
		t.Fatalf("CreateServer: %v", err)
	}

	// Ten minutes from 09:00, CPU 0, 10, 20... The server is off for the
	// last five, and server 99 doesn't exist.
	start := time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC)
	for i := range 10 {
		n := float64(i)
		servers := map[int64]ServerPoint{99: {CPUCores: 9}}
		if i < 5 {
			servers[id] = ServerPoint{CPUCores: n, MemoryUsed: 6 << 30, NetReceived: 1, NetSent: 2, DiskRead: 3, DiskWritten: 4}
		}
		host := &HostPoint{CPUPercent: 10 * n, Load1: n, MemoryUsed: 8 << 30, DiskUsed: 5, NetReceived: 6, NetSent: 7}
		if err := s.SaveHistory(ctx, start.Add(time.Duration(i)*time.Minute), host, servers); err != nil {
			t.Fatalf("SaveHistory: %v", err)
		}
	}

	// Two groups of five minutes.
	host, err := s.HostHistory(ctx, start, 5*time.Minute)
	if err != nil || len(host) != 2 {
		t.Fatalf("HostHistory = %d points, %v; want 2", len(host), err)
	}
	wantHost := HostPoint{At: start.Add(5 * time.Minute), CPUPercent: 70, CPUPeak: 90, Load1: 7,
		MemoryUsed: 8 << 30, DiskUsed: 5, NetReceived: 6, NetSent: 7}
	if host[1] != wantHost {
		t.Errorf("host\n got %+v\nwant %+v", host[1], wantHost)
	}

	// Only one group for the server: it was off during the second.
	server, err := s.ServerHistory(ctx, id, start, 5*time.Minute)
	if err != nil || len(server) != 1 {
		t.Fatalf("ServerHistory = %d points, %v; want 1", len(server), err)
	}
	wantServer := ServerPoint{At: start, CPUCores: 2, CPUPeak: 4, MemoryUsed: 6 << 30,
		NetReceived: 1, NetSent: 2, DiskRead: 3, DiskWritten: 4}
	if server[0] != wantServer {
		t.Errorf("server\n got %+v\nwant %+v", server[0], wantServer)
	}

	// The unknown server was skipped, not saved.
	if p, err := s.ServerHistory(ctx, 99, start, time.Minute); err != nil || len(p) != 0 {
		t.Errorf("server 99 has %d points, %v; want none", len(p), err)
	}

	// from leaves out everything before it.
	if p, err := s.HostHistory(ctx, start.Add(8*time.Minute), time.Minute); err != nil || len(p) != 2 {
		t.Errorf("from 09:08: %d points, %v; want 2", len(p), err)
	}
}

func TestSaveHistoryTwice(t *testing.T) {
	s, _ := openTestStore(t)
	ctx := context.Background()
	at := time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC)

	for _, cpu := range []float64{10, 20} {
		if err := s.SaveHistory(ctx, at, &HostPoint{CPUPercent: cpu}, nil); err != nil {
			t.Fatalf("SaveHistory: %v", err)
		}
	}
	// No host measurement: nothing to save, and no error.
	if err := s.SaveHistory(ctx, at.Add(time.Minute), nil, nil); err != nil {
		t.Fatalf("SaveHistory without a host: %v", err)
	}

	p, err := s.HostHistory(ctx, at, time.Minute)
	if err != nil || len(p) != 1 || p[0].CPUPercent != 20 {
		t.Errorf("got %+v, %v; want only the second one", p, err)
	}
}

func TestDeleteHistory(t *testing.T) {
	s, _ := openTestStore(t)
	ctx := context.Background()
	start := time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC)

	id, err := s.CreateServer(ctx, Server{Name: "mc", Game: "minecraft"})
	if err != nil {
		t.Fatalf("CreateServer: %v", err)
	}
	for i := range 4 {
		at := start.Add(time.Duration(i) * time.Minute)
		if err := s.SaveHistory(ctx, at, &HostPoint{}, map[int64]ServerPoint{id: {}}); err != nil {
			t.Fatalf("SaveHistory: %v", err)
		}
	}
	count := func() (host, server int) {
		t.Helper()
		h, err := s.HostHistory(ctx, start, time.Minute)
		if err != nil {
			t.Fatalf("HostHistory: %v", err)
		}
		v, err := s.ServerHistory(ctx, id, start, time.Minute)
		if err != nil {
			t.Fatalf("ServerHistory: %v", err)
		}
		return len(h), len(v)
	}

	if err := s.DeleteHistoryBefore(ctx, start.Add(3*time.Minute)); err != nil {
		t.Fatalf("DeleteHistoryBefore: %v", err)
	}
	if host, server := count(); host != 1 || server != 1 {
		t.Errorf("after the clean-up: %d and %d points, want 1 and 1", host, server)
	}

	// Deleting a server takes its history with it.
	if err := s.DeleteServer(ctx, id); err != nil {
		t.Fatalf("DeleteServer: %v", err)
	}
	if host, server := count(); host != 1 || server != 0 {
		t.Errorf("after deleting the server: %d and %d points, want 1 and 0", host, server)
	}
}
