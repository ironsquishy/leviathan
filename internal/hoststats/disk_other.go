//go:build !linux

package hoststats

import (
	"context"

	"github.com/shirou/gopsutil/v4/disk"
)

// diskUsage reports on the disk that holds path. This version is for
// developing on a Mac; see disk_linux.go for the real one.
func diskUsage(ctx context.Context, path string) (*disk.UsageStat, error) {
	return disk.UsageWithContext(ctx, path)
}
