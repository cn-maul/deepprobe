//go:build linux

package disk

import (
	"bufio"
	"context"
	"os"
	"strings"
	"syscall"
	"time"

	"github.com/cn-maul/deepprobe/internal/domain"
)

func (p *DiskProbe) Collect(ctx context.Context, req domain.CollectRequest) domain.ModuleResult {
	start := time.Now()
	result := domain.ModuleResult{
		Status: domain.StatusOK,
		Meta: domain.ModuleMeta{
			Privilege: "user",
			Source:    "procfs",
		},
	}

	drives := []interface{}{}

	file, err := os.Open("/proc/mounts")
	if err == nil {
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := scanner.Text()
			fields := strings.Fields(line)
			if len(fields) >= 4 {
				device := fields[0]
				mountPoint := fields[1]
				fsType := fields[2]

				if strings.HasPrefix(device, "/dev/") || strings.HasPrefix(device, "/") {
					var stat syscall.Statfs_t
					if err := syscall.Statfs(mountPoint, &stat); err == nil {
						totalBytes := uint64(stat.Blocks) * uint64(stat.Bsize)
						freeBytes := uint64(stat.Bfree) * uint64(stat.Bsize)
						availBytes := uint64(stat.Bavail) * uint64(stat.Bsize)
						usedBytes := totalBytes - freeBytes

						drives = append(drives, map[string]interface{}{
							"mount_point": mountPoint,
							"device":      device,
							"filesystem":  fsType,
							"total_bytes": totalBytes,
							"free_bytes":  availBytes,
							"used_bytes":  usedBytes,
						})
					}
				}
			}
		}
	}

	data := map[string]interface{}{
		"drives": drives,
	}

	result.Data = data
	result.Meta.DurationMs = time.Since(start).Milliseconds()

	return result
}
