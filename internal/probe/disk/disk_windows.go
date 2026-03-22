//go:build windows

package disk

import (
	"context"
	"syscall"
	"time"
	"unsafe"

	"github.com/cn-maul/deepprobe/internal/domain"
)

type DiskProbe struct{}

func New() *DiskProbe {
	return &DiskProbe{}
}

func (p *DiskProbe) Name() string {
	return "disk"
}

func (p *DiskProbe) Collect(ctx context.Context, req domain.CollectRequest) domain.ModuleResult {
	start := time.Now()
	result := domain.ModuleResult{
		Status: domain.StatusOK,
		Meta: domain.ModuleMeta{
			Privilege: "user",
			Source:    "kernel32",
		},
	}

	drives := []interface{}{}

	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	GetLogicalDriveStringsW := kernel32.NewProc("GetLogicalDriveStringsW")
	GetDriveTypeW := kernel32.NewProc("GetDriveTypeW")
	GetDiskFreeSpaceExW := kernel32.NewProc("GetDiskFreeSpaceExW")

	var size uint32
	ret, _, _ := GetLogicalDriveStringsW.Call(0, 0)
	size = uint32(ret)

	if size > 0 {
		buf := make([]uint16, size)
		GetLogicalDriveStringsW.Call(uintptr(len(buf)), uintptr(unsafe.Pointer(&buf[0])))

		i := 0
		for i < len(buf) {
			if buf[i] == 0 {
				break
			}

			j := i
			for j < len(buf) && buf[j] != 0 {
				j++
			}

			drivePath := syscall.UTF16ToString(buf[i:j])
			if len(drivePath) >= 2 {
				driveType, _, _ := GetDriveTypeW.Call(uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr(drivePath))))

				var totalBytes, freeBytes, totalAvailToCaller uint64
				GetDiskFreeSpaceExW.Call(
					uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr(drivePath))),
					uintptr(unsafe.Pointer(&totalAvailToCaller)),
					uintptr(unsafe.Pointer(&totalBytes)),
					uintptr(unsafe.Pointer(&freeBytes)),
				)

				driveTypeStr := "unknown"
				switch driveType {
				case 2:
					driveTypeStr = "removable"
				case 3:
					driveTypeStr = "fixed"
				case 4:
					driveTypeStr = "remote"
				case 5:
					driveTypeStr = "cdrom"
				case 6:
					driveTypeStr = "ramdisk"
				}

				drives = append(drives, map[string]interface{}{
					"mount_point": drivePath,
					"device":      drivePath,
					"filesystem":  "ntfs",
					"total_bytes": totalBytes,
					"free_bytes":  freeBytes,
					"used_bytes":  totalBytes - freeBytes,
					"drive_type":  driveTypeStr,
				})
			}

			i = j + 1
		}
	}

	data := map[string]interface{}{
		"drives": drives,
	}

	result.Data = data
	result.Meta.DurationMs = time.Since(start).Milliseconds()

	return result
}
