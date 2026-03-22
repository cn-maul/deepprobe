package app

import (
	"context"
	"encoding/json"
	"fmt"
	goos "os"
	goruntime "runtime"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/cn-maul/deepprobe/internal/config"
	"github.com/cn-maul/deepprobe/internal/domain"
	"github.com/cn-maul/deepprobe/internal/logger"
	"github.com/cn-maul/deepprobe/internal/probe/cpu"
	"github.com/cn-maul/deepprobe/internal/probe/disk"
	"github.com/cn-maul/deepprobe/internal/probe/host"
	"github.com/cn-maul/deepprobe/internal/probe/memory"
	"github.com/cn-maul/deepprobe/internal/probe/network"
	probeos "github.com/cn-maul/deepprobe/internal/probe/os"
	proberuntime "github.com/cn-maul/deepprobe/internal/probe/runtime"
)

type App struct {
	config *config.Config
	logger *logger.Logger
}

func New(cfg *config.Config, log *logger.Logger) *App {
	return &App{
		config: cfg,
		logger: log,
	}
}

func (a *App) Collect(ctx context.Context) (*domain.CollectResponse, error) {
	start := time.Now()

	modules := map[string]domain.Probe{
		"host":    host.New(),
		"os":      probeos.New(),
		"cpu":     cpu.New(),
		"memory":  memory.New(),
		"disk":    disk.New(),
		"network": network.New(),
		"runtime": proberuntime.New(),
	}

	if len(a.config.Modules) > 0 {
		filtered := make(map[string]domain.Probe)
		for _, name := range a.config.Modules {
			if probe, ok := modules[name]; ok {
				filtered[name] = probe
			} else {
				a.logger.Warn("module not found: %s", name)
			}
		}
		if len(filtered) > 0 {
			modules = filtered
		}
	}

	req := domain.CollectRequest{
		AllowSensitive: a.config.IncludeSensitive,
		Verbose:        a.config.LogLevel == "debug",
		Platform:       goruntime.GOOS,
	}

	result := &domain.CollectResponse{
		SchemaVersion: "1.0.0",
		ToolVersion:   "0.1.0",
		HostContext: domain.HostContext{
			Platform: goruntime.GOOS,
			Arch:     goruntime.GOARCH,
		},
		Modules: make(map[string]domain.ModuleResult),
	}

	g, ctx := errgroup.WithContext(ctx)

	type moduleResult struct {
		name   string
		result domain.ModuleResult
	}
	results := make(chan moduleResult, len(modules))

	for name, probe := range modules {
		name := name
		probe := probe
		g.Go(func() error {
			probeCtx, cancel := context.WithTimeout(ctx, time.Second)
			defer cancel()

			result := probe.Collect(probeCtx, req)
			results <- moduleResult{name, result}
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		a.logger.Error("collection failed: %v", err)
	}

	close(results)

	failedModules := []string{}
	for r := range results {
		result.Modules[r.name] = r.result
		if r.result.Status == domain.StatusFailed {
			failedModules = append(failedModules, r.name)
		}
	}

	hostname, _ := goos.Hostname()
	result.HostContext.Hostname = hostname

	duration := time.Since(start)
	result.DurationMs = duration.Milliseconds()
	result.CollectedAt = time.Now().UTC()

	result.Summary = domain.Summary{
		Status:        domain.StatusOK,
		TotalModules:  len(result.Modules),
		FailedModules: failedModules,
	}

	if len(failedModules) > 0 {
		result.Summary.Status = domain.StatusPartial
	}

	return result, nil
}

func (a *App) Output(resp *domain.CollectResponse) error {
	if a.config.Format == "json" {
		return a.outputJSON(resp)
	}
	return a.outputText(resp)
}

func (a *App) outputJSON(resp *domain.CollectResponse) error {
	encoder := json.NewEncoder(goos.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(resp)
}

func (a *App) outputText(resp *domain.CollectResponse) error {
	fmt.Fprintf(goos.Stdout, "=== DeepProbe System Report ===\n\n")
	fmt.Fprintf(goos.Stdout, "Collected at: %s\n", resp.CollectedAt.Format(time.RFC3339))
	fmt.Fprintf(goos.Stdout, "Duration: %dms\n\n", resp.DurationMs)

	fmt.Fprintf(goos.Stdout, "Host: %s (%s/%s)\n\n",
		resp.HostContext.Hostname,
		resp.HostContext.Platform,
		resp.HostContext.Arch)

	for name, result := range resp.Modules {
		fmt.Fprintf(goos.Stdout, "[%s] Status: %s\n", name, result.Status)
		fmt.Fprintf(goos.Stdout, "  Duration: %dms\n", result.Meta.DurationMs)
		fmt.Fprintf(goos.Stdout, "  Source: %s\n", result.Meta.Source)

		data, _ := json.MarshalIndent(result.Data, "  ", "  ")
		fmt.Fprintf(goos.Stdout, "  Data: %s\n", string(data))

		if len(result.Errors) > 0 {
			fmt.Fprintf(goos.Stdout, "  Errors:\n")
			for _, err := range result.Errors {
				fmt.Fprintf(goos.Stdout, "    - %s: %s\n", err.Code, err.Message)
			}
		}
		fmt.Fprintf(goos.Stdout, "\n")
	}

	fmt.Fprintf(goos.Stdout, "Summary:\n")
	fmt.Fprintf(goos.Stdout, "  Status: %s\n", resp.Summary.Status)
	fmt.Fprintf(goos.Stdout, "  Total Modules: %d\n", resp.Summary.TotalModules)
	if len(resp.Summary.FailedModules) > 0 {
		fmt.Fprintf(goos.Stdout, "  Failed: %v\n", resp.Summary.FailedModules)
	}

	return nil
}
