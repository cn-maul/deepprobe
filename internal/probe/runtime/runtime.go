package runtime

import (
	"context"
	"time"

	"github.com/cn-maul/deepprobe/internal/domain"
)

type RuntimeProbe struct{}

func New() *RuntimeProbe {
	return &RuntimeProbe{}
}

func (p *RuntimeProbe) Name() string {
	return "runtime"
}

func (p *RuntimeProbe) Collect(ctx context.Context, req domain.CollectRequest) domain.ModuleResult {
	start := time.Now()
	result := domain.ModuleResult{
		Status: domain.StatusOK,
		Meta: domain.ModuleMeta{
			Privilege: "user",
			Source:    "path_scan",
		},
	}

	data := map[string]interface{}{
		"go":     detectGo(),
		"python": detectPython(),
		"node":   detectNode(),
		"java":   detectJava(),
		"docker": detectDocker(),
	}

	result.Data = data
	result.Meta.DurationMs = time.Since(start).Milliseconds()

	return result
}
