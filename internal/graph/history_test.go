package graph

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/99designs/gqlgen/client"
	"github.com/ironsquishy/leviathan/internal/service"
	"github.com/ironsquishy/leviathan/internal/store"
)

// fakeHistory satisfies historyService and remembers what it was asked.
type fakeHistory struct {
	gotID    int64
	gotRange service.ChartRange
	err      error
}

var chartTime = time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC)

func (f *fakeHistory) Host(_ context.Context, r service.ChartRange) ([]store.HostPoint, error) {
	f.gotRange = r
	return []store.HostPoint{{At: chartTime, CPUPercent: 20, CPUPeak: 90, DiskUsed: 6 << 30}}, f.err
}

func (f *fakeHistory) Server(_ context.Context, id int64, r service.ChartRange) ([]store.ServerPoint, error) {
	f.gotID, f.gotRange = id, r
	return []store.ServerPoint{{At: chartTime, CPUCores: 1.5, CPUPeak: 3, MemoryUsed: 6 << 30, DiskWritten: 7}}, f.err
}

func TestCharts(t *testing.T) {
	h := &fakeHistory{}
	c := client.New(NewHandler(&Resolver{History: h}, Options{}))

	var host struct {
		HostChart []struct {
			At                            string
			CPUPercent, CPUPeak, DiskUsed float64
		}
	}
	c.MustPost(`{ hostChart(range: WEEK) { at cpuPercent cpuPeak diskUsed } }`, &host)
	if len(host.HostChart) != 1 || h.gotRange != service.ChartWeek {
		t.Fatalf("got %+v for range %s", host.HostChart, h.gotRange)
	}
	if p := host.HostChart[0]; p.At != "2026-12-23T09:00:00Z" || p.CPUPercent != 20 || p.CPUPeak != 90 || p.DiskUsed != 6<<30 {
		t.Errorf("host point = %+v", p)
	}

	var server struct {
		ServerChart []struct{ CPUCores, CPUPeak, MemoryUsed, DiskWritten float64 }
	}
	c.MustPost(`{ serverChart(id: "7", range: DAY) { cpuCores cpuPeak memoryUsed diskWritten } }`, &server)
	if len(server.ServerChart) != 1 || h.gotID != 7 || h.gotRange != service.ChartDay {
		t.Fatalf("got %+v for server %d, range %s", server.ServerChart, h.gotID, h.gotRange)
	}
	if p := server.ServerChart[0]; p.CPUCores != 1.5 || p.CPUPeak != 3 || p.MemoryUsed != 6<<30 || p.DiskWritten != 7 {
		t.Errorf("server point = %+v", p)
	}
}

func TestChartErrors(t *testing.T) {
	c := client.New(NewHandler(&Resolver{History: &fakeHistory{err: service.ErrForbidden}}, Options{}))

	for query, want := range map[string]string{
		`{ hostChart(range: DAY) { at } }`:              service.ErrForbidden.Error(),
		`{ serverChart(id: "7", range: DAY) { at } }`:   service.ErrForbidden.Error(),
		`{ serverChart(id: "abc", range: DAY) { at } }`: errInvalidID.Error(),
		`{ hostChart(range: YEAR) { at } }`:             "ChartRange",
	} {
		var resp any
		if err := c.Post(query, &resp); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v, want %q", query, err, want)
		}
	}
}
