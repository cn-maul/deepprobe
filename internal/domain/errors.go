package domain

import "errors"

var (
	ErrPermissionDenied = errors.New("permission denied")
	ErrTimeout          = errors.New("operation timeout")
	ErrNotSupported     = errors.New("not supported on this platform")
	ErrModuleNotFound   = errors.New("module not found")
	ErrInvalidConfig    = errors.New("invalid configuration")
)

const (
	StatusOK      = "ok"
	StatusWarn    = "warn"
	StatusFailed  = "failed"
	StatusPartial = "partial"
	StatusSkipped = "skipped"
)

const (
	ErrCodePermissionDenied = "PERMISSION_DENIED"
	ErrCodeTimeout          = "TIMEOUT"
	ErrCodeNotSupported     = "NOT_SUPPORTED"
	ErrCodeNotFound         = "NOT_FOUND"
	ErrCodeInternal         = "INTERNAL_ERROR"
)
