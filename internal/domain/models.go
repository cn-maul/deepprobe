package domain

import (
	"context"
	"time"
)

type CollectResponse struct {
	SchemaVersion   string                 `json:"schema_version"`
	ToolVersion     string                 `json:"tool_version"`
	CollectedAt     time.Time              `json:"collected_at"`
	DurationMs      int64                  `json:"duration_ms"`
	HostContext     HostContext            `json:"host_context"`
	Modules         map[string]ModuleResult `json:"modules"`
	Summary         Summary                `json:"summary"`
}

type HostContext struct {
	Hostname   string `json:"hostname"`
	Platform   string `json:"platform"`
	Arch       string `json:"arch"`
}

type ModuleResult struct {
	Status   string     `json:"status"`
	Data     any        `json:"data,omitempty"`
	Errors   []ErrorObject `json:"errors,omitempty"`
	Warnings []WarningObject `json:"warnings,omitempty"`
	Meta     ModuleMeta `json:"meta"`
}

type ModuleMeta struct {
	DurationMs  int64  `json:"duration_ms"`
	Privilege   string `json:"privilege"`
	Source      string `json:"source"`
}

type Summary struct {
	Status       string   `json:"status"`
	TotalModules int      `json:"total_modules"`
	FailedModules []string `json:"failed_modules,omitempty"`
}

type ErrorObject struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Retryable bool   `json:"retryable"`
	Module    string `json:"module"`
}

type WarningObject struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Probe interface {
	Name() string
	Collect(ctx context.Context, req CollectRequest) ModuleResult
}

type CollectRequest struct {
	AllowSensitive bool
	Verbose        bool
	Platform       string
}
