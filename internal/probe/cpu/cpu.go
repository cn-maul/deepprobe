package cpu

import (
	"context"
	"runtime"
	"time"

	"github.com/cn-maul/deepprobe/internal/domain"
)

type CPUProbe struct{}

func New() *CPUProbe {
	return &CPUProbe{}
}

func (p *CPUProbe) Name() string {
	return "cpu"
}

func (p *CPUProbe) Collect(ctx context.Context, req domain.CollectRequest) domain.ModuleResult {
	start := time.Now()
	result := domain.ModuleResult{
		Status: domain.StatusOK,
		Meta: domain.ModuleMeta{
			Privilege: "user",
			Source:    "runtime",
		},
	}

	data := map[string]interface{}{
		"vendor":           getVendor(),
		"model":            getModel(),
		"physical_cores":   getPhysicalCores(),
		"logical_cores":    runtime.NumCPU(),
		"frequency_mhz":    getFrequency(),
		"instruction_sets": getInstructionSets(),
	}

	result.Data = data
	result.Meta.DurationMs = time.Since(start).Milliseconds()

	return result
}
