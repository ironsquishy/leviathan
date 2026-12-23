// Package hoststats reads how busy the machine is: CPU, memory, disk and
// network. It only reads numbers; the service layer decides who sees them.
package hoststats

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/net"
)

// Sample is the state of the machine at one moment. Sizes are in bytes.
type Sample struct {
	At time.Time

	CPUPercent float64 // all cores together, 0-100, since the last Read
	CPUCount   int     // logical cores
	Load1      float64 // tasks running or waiting, averaged over 1 minute
	Load5      float64
	Load15     float64

	MemoryTotal uint64
	MemoryUsed  uint64 // not counting cache, which programs can take back
	SwapTotal   uint64
	SwapUsed    uint64

	// The disk that holds the data folder.
	DiskTotal uint64
	DiskUsed  uint64
	DiskFree  uint64 // can be less than total - used: Linux reserves some for root

	// Bytes per second since the last Read.
	NetReceived float64
	NetSent     float64

	Uptime time.Duration
}

// Reader takes samples. CPU and network are measured between two calls to
// Read, so the first sample has no useful value for them. Use one Reader
// from one goroutine; it isn't safe for concurrent use.
type Reader struct {
	diskPath string
	lastNet  map[string]traffic // per network interface
	lastAt   time.Time
}

// traffic is the bytes one network interface has handled since boot.
type traffic struct{ received, sent uint64 }

// NewReader returns a Reader that reports on the disk holding diskPath.
func NewReader(diskPath string) *Reader {
	return &Reader{diskPath: diskPath}
}

// Read takes a sample. If any part can't be read it returns an error
// rather than a sample with zeros in it, which would look like real data.
func (r *Reader) Read(ctx context.Context) (Sample, error) {
	// Each call has its own error; Join below reports all that failed.
	percent, errCPU := cpu.PercentWithContext(ctx, 0, false)
	count, errCount := cpu.CountsWithContext(ctx, true)
	avg, errLoad := load.AvgWithContext(ctx)
	memory, errMem := mem.VirtualMemoryWithContext(ctx)
	swap, errSwap := mem.SwapMemoryWithContext(ctx)
	usage, errDisk := disk.UsageWithContext(ctx, r.diskPath)
	counters, errNet := net.IOCountersWithContext(ctx, true)
	uptime, errUptime := host.UptimeWithContext(ctx)

	if errCPU == nil && len(percent) != 1 {
		errCPU = fmt.Errorf("cpu: got %d values, want 1", len(percent))
	}

	if err := errors.Join(errCPU, errCount, errLoad, errMem, errSwap, errDisk, errNet, errUptime); err != nil {
		return Sample{}, fmt.Errorf("read host stats: %w", err)
	}

	now := time.Now()
	current := physicalTraffic(counters)
	received, sent := rates(r.lastNet, current, now.Sub(r.lastAt))

	r.lastNet, r.lastAt = current, now

	return Sample{
		At:          now,
		CPUPercent:  percent[0],
		CPUCount:    count,
		Load1:       avg.Load1,
		Load5:       avg.Load5,
		Load15:      avg.Load15,
		MemoryTotal: memory.Total,
		MemoryUsed:  memory.Total - min(memory.Available, memory.Total),
		SwapTotal:   swap.Total,
		SwapUsed:    swap.Used,
		DiskTotal:   usage.Total,
		DiskUsed:    usage.Used,
		DiskFree:    usage.Free,
		NetReceived: received,
		NetSent:     sent,
		Uptime:      time.Duration(uptime) * time.Second,
	}, nil
}

// virtualPrefixes are interfaces that never leave the machine: loopback
// and Docker's internal networks. A game server's traffic crosses those
// and then the real network card, so counting both would double it.
var virtualPrefixes = []string{"lo", "docker", "br-", "veth", "virbr"}

// physicalTraffic keeps the interfaces that reach the outside network.
func physicalTraffic(counters []net.IOCountersStat) map[string]traffic {
	out := make(map[string]traffic, len(counters))
next:
	for _, c := range counters {
		for _, p := range virtualPrefixes {
			if strings.HasPrefix(c.Name, p) {
				continue next // the outer loop, not this one
			}
		}
		out[c.Name] = traffic{received: c.BytesRecv, sent: c.BytesSent}
	}
	return out
}

// rates returns bytes per second between two readings. Interfaces that
// just appeared, or whose counter went back to zero, are skipped: their
// totals would show up as a huge spike.
func rates(before, after map[string]traffic, elapsed time.Duration) (received, sent float64) {
	if elapsed <= 0 {
		return 0, 0
	}
	for name, a := range after {
		b, ok := before[name]
		// These are unsigned, so check first: 1 - 2 would be enormous.
		if !ok || a.received < b.received || a.sent < b.sent {
			continue
		}
		received += float64(a.received - b.received)
		sent += float64(a.sent - b.sent)
	}
	secs := elapsed.Seconds()
	return received / secs, sent / secs
}
