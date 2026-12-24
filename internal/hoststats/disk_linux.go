package hoststats

import (
	"context"
	"fmt"
	"syscall"

	"github.com/shirou/gopsutil/v4/disk"
)

// diskUsage reports on the disk that holds path.
//
// It doesn't use gopsutil, which multiplies by the wrong one of two block
// sizes. They're equal on normal disks, but not on folders shared by
// Docker Desktop or over a network, where sizes came out 256 times too big.
func diskUsage(_ context.Context, path string) (*disk.UsageStat, error) {
	var fs syscall.Statfs_t
	if err := syscall.Statfs(path, &fs); err != nil {
		return nil, fmt.Errorf("disk usage of %s: %w", path, err)
	}

	// Blocks are counted in Frsize. Bsize is only the best size to read
	// and write in, except on very old systems that leave Frsize empty.
	size := uint64(fs.Frsize)
	if size == 0 {
		size = uint64(fs.Bsize)
	}

	return &disk.UsageStat{
		Path:  path,
		Total: fs.Blocks * size,
		Used:  (fs.Blocks - fs.Bfree) * size,
		Free:  fs.Bavail * size,
	}, nil
}
