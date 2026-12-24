package service

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ironsquishy/leviathan/internal/docker"
	"github.com/ironsquishy/leviathan/internal/hoststats"
	"github.com/ironsquishy/leviathan/internal/store"
)

// fakeMeter returns fixed stats and remembers what it was asked for.
type fakeMeter struct {
	stats map[string]docker.Stats
	err   error
	asked []string
}

func (f *fakeMeter) Read(_ context.Context, ids []string) (map[string]docker.Stats, error) {
	f.asked = ids
	return f.stats, f.err
}

// newHistoryTest returns a History on a real database with two servers:
// 1 has the container "cid", 2 has none yet.
func newHistoryTest(t *testing.T) (*History, *fakeMeter) {
	t.Helper()
	ctx := context.Background()

	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { st.Close() })

	for _, name := range []string{"mc", "new"} {
		if _, err := st.CreateServer(ctx, store.Server{Name: name, Game: "minecraft"}); err != nil {
			t.Fatalf("CreateServer: %v", err)
		}
	}
	if err := st.SetContainerID(ctx, 1, "cid"); err != nil {
		t.Fatalf("SetContainerID: %v", err)
	}

	m := &fakeMeter{stats: map[string]docker.Stats{"cid": {CPUCores: 1.5, MemoryUsed: 6 << 30, DiskWritten: 7}}}
	return NewHistory(st, NewHost(&fakeHost{}), m), m
}

func TestHistorySave(t *testing.T) {
	h, meter := newHistoryTest(t)
	now := time.Now()
	from := now.Add(-time.Minute)

	// The first sample is from before this minute, so it doesn't count.
	h.host.add(hoststats.Sample{At: from, CPUPercent: 100})
	h.host.add(hoststats.Sample{At: from.Add(20 * time.Second), CPUPercent: 10, MemoryUsed: 6 << 30})
	h.host.add(hoststats.Sample{At: from.Add(40 * time.Second), CPUPercent: 30, MemoryUsed: 8 << 30})

	if err := h.save(context.Background(), from, now); err != nil {
		t.Fatalf("save: %v", err)
	}
	if len(meter.asked) != 1 || meter.asked[0] != "cid" {
		t.Errorf("measured %q, want only the server with a container", meter.asked)
	}

	host, err := h.Host(as(RoleOperator), ChartDay)
	if err != nil || len(host) != 1 {
		t.Fatalf("Host = %d points, %v; want 1", len(host), err)
	}
	if p := host[0]; p.CPUPercent != 20 || p.MemoryUsed != 7<<30 {
		t.Errorf("host = %+v, want the average of the last two samples", p)
	}

	server, err := h.Server(as(RoleVisitor), 1, ChartWeek)
	if err != nil || len(server) != 1 || server[0].CPUCores != 1.5 || server[0].DiskWritten != 7 {
		t.Fatalf("Server = %+v, %v; want one point", server, err)
	}

	// A week later nothing of it is left.
	h.prune(context.Background(), now.Add(HistoryRetention+time.Second))
	if server, err := h.Server(as(RoleVisitor), 1, ChartWeek); err != nil || len(server) != 0 {
		t.Errorf("after the clean-up: %d points, %v; want none", len(server), err)
	}
}

// TestHistorySaveWithoutDocker: the machine's row doesn't need Docker.
func TestHistorySaveWithoutDocker(t *testing.T) {
	h, meter := newHistoryTest(t)
	meter.stats, meter.err = nil, errors.New("docker is down")
	now := time.Now()
	h.host.add(hoststats.Sample{At: now, CPUPercent: 10})

	if err := h.save(context.Background(), now.Add(-time.Minute), now); !errors.Is(err, meter.err) {
		t.Errorf("err = %v, want the Docker error", err)
	}
	if host, err := h.Host(as(RoleOperator), ChartDay); err != nil || len(host) != 1 {
		t.Errorf("Host = %d points, %v; want 1", len(host), err)
	}
}

func TestHistoryAccess(t *testing.T) {
	h, _ := newHistoryTest(t)

	for _, role := range Roles() {
		_, err := h.Host(as(role), ChartDay)
		if role.Can(PermHostView) && err != nil {
			t.Errorf("%s host: %v, want allowed", role, err)
		}
		if !role.Can(PermHostView) && !errors.Is(err, ErrForbidden) {
			t.Errorf("%s host: err = %v, want ErrForbidden", role, err)
		}
		if _, err := h.Server(as(role), 1, ChartDay); err != nil {
			t.Errorf("%s server: %v, want allowed", role, err)
		}
	}

	if _, err := h.Host(context.Background(), ChartDay); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("host, logged out: err = %v", err)
	}
	if _, err := h.Server(context.Background(), 1, ChartDay); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("server, logged out: err = %v", err)
	}
	if _, err := h.Server(as(RoleVisitor), 99, ChartDay); !errors.Is(err, ErrServerNotFound) {
		t.Errorf("unknown server: err = %v", err)
	}
	if _, err := h.Host(as(RoleOperator), "YEAR"); !errors.Is(err, ErrUnknownRange) {
		t.Errorf("unknown range: err = %v", err)
	}
}

// fakeHistoryStore counts calls. The embedded interface is nil, so a call
// to any other method panics.
type fakeHistoryStore struct {
	historyStore
	saves, prunes int
	err           error
}

func (f *fakeHistoryStore) ListServers(context.Context) ([]store.Server, error) { return nil, nil }

func (f *fakeHistoryStore) SaveHistory(context.Context, time.Time, *store.HostPoint, map[int64]store.ServerPoint) error {
	f.saves++
	return f.err
}

func (f *fakeHistoryStore) DeleteHistoryBefore(context.Context, time.Time) error {
	f.prunes++
	return nil
}

func TestHistoryRun(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		// Every save fails, and Run carries on all the same.
		st := &fakeHistoryStore{err: errors.New("disk is full")}
		go NewHistory(st, NewHost(&fakeHost{}), &fakeMeter{}).Run(ctx)

		time.Sleep(2*time.Hour + time.Second)
		synctest.Wait()
		if st.saves != 120 {
			t.Errorf("%d saves in two hours, want 120", st.saves)
		}
		if st.prunes != 3 {
			t.Errorf("%d clean-ups, want 3: at the start and every hour", st.prunes)
		}
	})
}
