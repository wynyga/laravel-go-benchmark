package models

// BenchmarkPoint is one second of a run, aggregated from k6's per-request samples.
type BenchmarkPoint struct {
	ID        int64   `json:"id"`
	RunID     int64   `json:"run_id"`
	Second    int     `json:"second"`
	RPS       int64   `json:"rps"`
	P50Ms     float64 `json:"p50_ms"`
	P95Ms     float64 `json:"p95_ms"`
	P99Ms     float64 `json:"p99_ms"`
	ErrorRate float64 `json:"error_rate"`
	Dropped   int64   `json:"dropped"`
	VUs       int64   `json:"vus" db:"vus"`
}
