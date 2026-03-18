package models

type ApplyStatus string

const (
	ApplyStatusSuccess ApplyStatus = "success"
	ApplyStatusFailed  ApplyStatus = "failed"
	ApplyStatusPartial ApplyStatus = "partial"
)

type ApplyOutcome struct {
	Status     ApplyStatus `json:"status"`
	Added      int         `json:"added"`
	Changed    int         `json:"changed"`
	Destroyed  int         `json:"destroyed"`
	Errors     []string    `json:"errors,omitempty"`
	DurationMs int64       `json:"duration_ms"`
}
