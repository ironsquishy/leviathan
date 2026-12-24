package graph

import (
	"context"
	"testing"

	"github.com/99designs/gqlgen/client"
	"github.com/ironsquishy/leviathan/internal/docker"
	"github.com/ironsquishy/leviathan/internal/service"
	"github.com/ironsquishy/leviathan/internal/store"
)

func (f fakeServers) UpdateLimits(_ context.Context, id int64, limits store.Limits) (service.Server, error) {
	return service.Server{ID: id, Status: service.StatusRunning, Limits: limits}, f.err
}

func TestUpdateServerLimits(t *testing.T) {
	c := client.New(NewHandler(&Resolver{Servers: fakeServers{}}, Options{}))

	type limits struct {
		MemoryMB *int
		CPUCores *float64
	}
	var both, one struct {
		UpdateServerLimits struct {
			ID     string
			Limits limits
		}
	}

	c.MustPost(`mutation { updateServerLimits(id: "7", limits: {memoryMB: 4096, cpuCores: 1.5}) { id limits { memoryMB cpuCores } } }`, &both)
	got := both.UpdateServerLimits
	if got.ID != "7" || got.Limits.MemoryMB == nil || *got.Limits.MemoryMB != 4096 || got.Limits.CPUCores == nil || *got.Limits.CPUCores != 1.5 {
		t.Errorf("both limits: got %+v", got)
	}

	// A limit that's left out is removed, and comes back as null.
	c.MustPost(`mutation { updateServerLimits(id: "7", limits: {cpuCores: 2}) { id limits { memoryMB cpuCores } } }`, &one)
	if l := one.UpdateServerLimits.Limits; l.MemoryMB != nil || l.CPUCores == nil || *l.CPUCores != 2 {
		t.Errorf("only CPU: got %+v", l)
	}
}

func TestServerStatsMemoryLimit(t *testing.T) {
	if got := toModelServerStats(docker.Stats{}); got.MemoryLimit != nil {
		t.Errorf("no limit: got %v, want null", *got.MemoryLimit)
	}
	if got := toModelServerStats(docker.Stats{MemoryLimit: 4 << 30}); got.MemoryLimit == nil || *got.MemoryLimit != 4<<30 {
		t.Errorf("4 GB limit: got %v", got.MemoryLimit)
	}
}
