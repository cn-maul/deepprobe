//go:build windows

package memory

import (
	"context"
	"syscall"
	"time"
	"unsafe"

	"github.com/cn-maul/deepprobe/internal/domain"
)

type MemoryProbe struct{}

func New() *MemoryProbe {
	return &MemoryProbe{}
}

func (p *MemoryProbe) Name() string {
	return "memory"
}

func (p *MemoryProbe) Collect(ctx context.Context, req domain.CollectRequest) domain.ModuleResult {
	start := time.Now()
	result := domain.ModuleResult{
		Status: domain.StatusOK,
		Meta: domain.ModuleMeta{
			Privilege: "user",
			Source:    "kernel32",
		},
	}

	type MEMORYSTATUSEX struct {
		length               uint32
		MemoryLoad           uint32
		TotalPhys            uint64
		AvailPhys            uint64
		TotalPageFile        uint64
		AvailPageFile        uint64
		TotalVirtual         uint64
		AvailVirtual         uint64
		AvailExtendedVirtual uint64
	}

	var memStatus MEMORYSTATUSEX
	memStatus.length = uint32(unsafe.Sizeof(memStatus))

	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	globalMemoryStatusEx := kernel32.NewProc("GlobalMemoryStatusEx")
	ret, _, _ := globalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&memStatus)))

	data := map[string]interface{}{}

	if ret != 0 {
		data["total_bytes"] = memStatus.TotalPhys
		data["available_bytes"] = memStatus.AvailPhys
		data["used_bytes"] = memStatus.TotalPhys - memStatus.AvailPhys
		data["swap_total"] = memStatus.TotalPageFile
		data["swap_used"] = memStatus.TotalPageFile - memStatus.AvailPageFile
	} else {
		data["total_bytes"] = uint64(0)
		data["available_bytes"] = uint64(0)
		data["used_bytes"] = uint64(0)
		data["swap_total"] = uint64(0)
		data["swap_used"] = uint64(0)
	}

	result.Data = data
	result.Meta.DurationMs = time.Since(start).Milliseconds()

	return result
}
