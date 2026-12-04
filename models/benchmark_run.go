package models

import (
	"time"

	"go.laravel.com/db"
)

type RunStatus string

const (
	RunQueued  RunStatus = "queued"
	RunRunning RunStatus = "running"
	RunDone    RunStatus = "done"
	RunFailed  RunStatus = "failed"
)

type Stage struct {
	Target   int    `json:"target"`
	Duration string `json:"duration"`
}

type RunConfig struct {
	StartRate int     `json:"startRate"`
	Stages    []Stage `json:"stages"`
}

type BenchmarkRun struct {
	ID         int64              `json:"id"`
	Scenario   string             `json:"scenario"`
	Status     RunStatus          `json:"status"`
	Config     db.JSON[RunConfig] `json:"config"`
	StartedAt  *time.Time         `json:"started_at"`
	FinishedAt *time.Time         `json:"finished_at"`
	Error      *string            `json:"error"`

	TotalRequests     *int64   `json:"total_requests"`
	AvgRPS            *float64 `json:"avg_rps"`
	P50Ms             *float64 `json:"p50_ms"`
	P95Ms             *float64 `json:"p95_ms"`
	P99Ms             *float64 `json:"p99_ms"`
	ErrorRate         *float64 `json:"error_rate"`
	DroppedIterations *int64   `json:"dropped_iterations"`

	LaravelVersion string    `json:"laravel_version"`
	K6Version      *string   `json:"k6_version"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
