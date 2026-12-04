package benchmark

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"runtime/debug"
	"strings"

	laravel "go.laravel.com"

	"app/models"
)

type Request struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Body   any    `json:"body,omitempty"`
}

type Scenario struct {
	Key     string  `json:"key"`
	Label   string  `json:"label"`
	Request Request `json:"request"`
}

var Scenarios = []Scenario{
	{Key: "plaintext", Label: "Plaintext", Request: Request{Method: "GET", Path: "/bench/plaintext"}},
	{Key: "json", Label: "JSON", Request: Request{Method: "GET", Path: "/bench/json"}},
}

// Smoke is the only load profile until presets and the stage editor arrive...
var Smoke = models.RunConfig{
	StartRate: 10,
	Stages:    []models.Stage{{Target: 50, Duration: "10s"}},
}

func Keys() []string {
	keys := make([]string, len(Scenarios))
	for i, scenario := range Scenarios {
		keys[i] = scenario.Key
	}

	return keys
}

func Find(key string) (Scenario, bool) {
	for _, scenario := range Scenarios {
		if scenario.Key == key {
			return scenario, true
		}
	}

	return Scenario{}, false
}

type k6Config struct {
	StartRate       int            `json:"startRate"`
	PreAllocatedVUs int            `json:"preAllocatedVUs"`
	MaxVUs          int            `json:"maxVUs"`
	Stages          []models.Stage `json:"stages"`
	Request         Request        `json:"request"`
}

// K6Config is the file k6/bench.js reads, built from the run so the browser never picks the request.
func K6Config(run models.BenchmarkRun) ([]byte, error) {
	scenario, ok := Find(run.Scenario)
	if !ok {
		return nil, fmt.Errorf("benchmark: unknown scenario %q", run.Scenario)
	}

	return json.Marshal(k6Config{
		StartRate:       run.Config.V.StartRate,
		PreAllocatedVUs: 50,
		MaxVUs:          500,
		Stages:          run.Config.V.Stages,
		Request:         scenario.Request,
	})
}

type Summary struct {
	TotalRequests     int64   `json:"total_requests"`
	AvgRPS            float64 `json:"avg_rps"`
	P50Ms             float64 `json:"p50_ms"`
	P95Ms             float64 `json:"p95_ms"`
	P99Ms             float64 `json:"p99_ms"`
	ErrorRate         float64 `json:"error_rate"`
	DroppedIterations int64   `json:"dropped_iterations"`
}

// ParseSummary reads the JSON line that handleSummary in k6/bench.js prints last.
func ParseSummary(output string) (Summary, error) {
	lines := strings.Split(strings.TrimSpace(output), "\n")
	last := strings.TrimSpace(lines[len(lines)-1])
	if last == "" {
		return Summary{}, errors.New("benchmark: k6 printed no summary")
	}

	var summary Summary
	if err := json.Unmarshal([]byte(last), &summary); err != nil {
		return Summary{}, fmt.Errorf("benchmark: read k6 summary: %w", err)
	}

	return summary, nil
}

// FrameworkVersion reports go.laravel.com's version from go.mod, since laravel.Version in v0.2.0 still says 0.1.0...
func FrameworkVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range info.Deps {
			if dep.Path == "go.laravel.com" {
				return dep.Version
			}
		}
	}

	return "v" + laravel.Version
}

// K6Version picks "v2.4.0" out of "k6.exe v2.4.0 (commit/..., go1.26.11, windows/amd64)".
func K6Version(output string) string {
	for field := range strings.FieldsSeq(output) {
		if strings.HasPrefix(field, "v") {
			return field
		}
	}

	return strings.TrimSpace(output)
}
