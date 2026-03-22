package os

import (
	"context"
	"runtime"
	"time"

	"github.com/cn-maul/deepprobe/internal/domain"
)

type OSProbe struct{}

func New() *OSProbe {
	return &OSProbe{}
}

func (p *OSProbe) Name() string {
	return "os"
}

func (p *OSProbe) Collect(ctx context.Context, req domain.CollectRequest) domain.ModuleResult {
	start := time.Now()
	result := domain.ModuleResult{
		Status: domain.StatusOK,
		Meta: domain.ModuleMeta{
			Privilege: "user",
			Source:    "runtime",
		},
	}

	data := map[string]interface{}{
		"family":              getOSFamily(),
		"distribution":        getDistribution(),
		"version":             getVersion(),
		"kernel_version":      getKernelVersion(),
		"architecture":        runtime.GOARCH,
		"virtualization_role": getVirtualizationRole(),
	}

	result.Data = data
	result.Meta.DurationMs = time.Since(start).Milliseconds()

	return result
}

func getOSFamily() string {
	switch runtime.GOOS {
	case "windows":
		return "windows"
	case "linux":
		return "linux"
	case "darwin":
		return "darwin"
	default:
		return "unknown"
	}
}
