//go:build linux

package memory

import (
	"bufio"
	"context"
	"os"
	"strconv"
	"strings"
	"time"
)

func (p *MemoryProbe) Collect(ctx context.Context, req domain.CollectRequest) domain.ModuleResult {
	start := time.Now()
	result := domain.ModuleResult{
		Status: domain.StatusOK,
		Meta: domain.ModuleMeta{
			Privilege: "user",
			Source:    "procfs",
		},
	}

	data := map[string]interface{}{
		"total_bytes":     uint64(0),
		"available_bytes": uint64(0),
		"used_bytes":      uint64(0),
		"swap_total":      uint64(0),
		"swap_used":       uint64(0),
	}

	file, err := os.Open("/proc/meminfo")
	if err != nil {
		result.Status = domain.StatusFailed
		result.Meta.DurationMs = time.Since(start).Milliseconds()
		result.Data = data
		return result
	}
	defer file.Close()

	values := make(map[string]uint64)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			key := strings.TrimSuffix(fields[0], ":")
			value, err := strconv.ParseUint(fields[1], 10, 64)
			if err == nil {
				values[key] = value * 1024
			}
		}
	}

	if total, ok := values["MemTotal"]; ok {
		data["total_bytes"] = total
	}
	if available, ok := values["MemAvailable"]; ok {
		data["available_bytes"] = available
	} else if free, ok := values["MemFree"]; ok {
		data["available_bytes"] = free
	}

	if total, ok := data["total_bytes"].(uint64); ok {
		if available, ok := data["available_bytes"].(uint64); ok {
			data["used_bytes"] = total - available
		}
	}

	if swapTotal, ok := values["SwapTotal"]; ok {
		data["swap_total"] = swapTotal
	}
	if swapFree, ok := values["SwapFree"]; ok {
		if swapTotal, ok := data["swap_total"].(uint64); ok {
			data["swap_used"] = swapTotal - swapFree
		}
	}

	result.Data = data
	result.Meta.DurationMs = time.Since(start).Milliseconds()

	return result
}
