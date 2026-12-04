package benchmark

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"math"
	"slices"
	"time"

	"app/models"
)

// Recorder receives k6's stdout (`--out json=-` samples, then the handleSummary line)
// and folds the samples into one point per second, so no raw sample is kept.
type Recorder struct {
	pending []byte
	start   time.Time
	seconds []*second
	summary *Summary
}

type second struct {
	requests  int64
	failed    int64
	dropped   int64
	vus       int64
	hasVUs    bool
	durations []float64
}

type sample struct {
	Type   string `json:"type"`
	Metric string `json:"metric"`
	Data   struct {
		Time  time.Time `json:"time"`
		Value float64   `json:"value"`
	} `json:"data"`
}

// k6 writes "metric" first on every sample, so unused metrics are skipped without decoding...
var (
	samplePrefix     = []byte(`{"metric":"`)
	definitionPrefix = []byte(`{"type":"Metric"`)
	usedMetrics      = [][]byte{
		[]byte(`{"metric":"http_reqs"`),
		[]byte(`{"metric":"http_req_duration"`),
		[]byte(`{"metric":"http_req_failed"`),
		[]byte(`{"metric":"dropped_iterations"`),
		[]byte(`{"metric":"vus"`),
	}
)

func (r *Recorder) Write(p []byte) (int, error) {
	r.pending = append(r.pending, p...)

	for {
		end := bytes.IndexByte(r.pending, '\n')
		if end < 0 {
			break
		}

		r.line(bytes.TrimSpace(r.pending[:end]))
		r.pending = r.pending[end+1:]
	}

	r.pending = append([]byte(nil), r.pending...)

	return len(p), nil
}

// Summary flushes a last line without a newline and returns the summary k6 printed.
func (r *Recorder) Summary() (Summary, error) {
	if len(r.pending) > 0 {
		r.line(bytes.TrimSpace(r.pending))
		r.pending = nil
	}

	if r.summary == nil {
		return Summary{}, errors.New("benchmark: k6 printed no summary")
	}

	return *r.summary, nil
}

func (r *Recorder) Points() []models.BenchmarkPoint {
	points := make([]models.BenchmarkPoint, 0, len(r.seconds))

	var vus int64
	for i, s := range r.seconds {
		if s == nil {
			s = &second{}
		}
		if s.hasVUs {
			vus = s.vus
		}

		slices.Sort(s.durations)

		point := models.BenchmarkPoint{
			Second:  i,
			RPS:     s.requests,
			P50Ms:   percentile(s.durations, 0.50),
			P95Ms:   percentile(s.durations, 0.95),
			P99Ms:   percentile(s.durations, 0.99),
			Dropped: s.dropped,
			VUs:     vus,
		}
		if s.requests > 0 {
			point.ErrorRate = float64(s.failed) / float64(s.requests)
		}

		points = append(points, point)
	}

	return points
}

func (r *Recorder) line(line []byte) {
	if len(line) == 0 || bytes.HasPrefix(line, definitionPrefix) {
		return
	}

	if bytes.HasPrefix(line, samplePrefix) {
		if !isUsedMetric(line) {
			return
		}

		var s sample
		if err := json.Unmarshal(line, &s); err == nil && s.Type == "Point" {
			r.add(s)
		}

		return
	}

	if !bytes.Contains(line, []byte(`"total_requests"`)) {
		return
	}

	var summary Summary
	if err := json.Unmarshal(line, &summary); err == nil {
		r.summary = &summary
	}
}

func (r *Recorder) add(s sample) {
	if r.start.IsZero() {
		r.start = s.Data.Time.Truncate(time.Second)
	}

	index := max(int(s.Data.Time.Sub(r.start)/time.Second), 0)
	for len(r.seconds) <= index {
		r.seconds = append(r.seconds, nil)
	}
	if r.seconds[index] == nil {
		r.seconds[index] = &second{}
	}
	bucket := r.seconds[index]

	switch s.Metric {
	case "http_reqs":
		bucket.requests += int64(s.Data.Value)
	case "http_req_duration":
		bucket.durations = append(bucket.durations, s.Data.Value)
	case "http_req_failed":
		if s.Data.Value > 0 {
			bucket.failed++
		}
	case "dropped_iterations":
		bucket.dropped += int64(s.Data.Value)
	case "vus":
		bucket.vus = int64(s.Data.Value)
		bucket.hasVUs = true
	}
}

func isUsedMetric(line []byte) bool {
	for _, prefix := range usedMetrics {
		if bytes.HasPrefix(line, prefix) && len(line) > len(prefix) && line[len(prefix)] == ',' {
			return true
		}
	}

	return false
}

// percentile interpolates between the closest ranks of sorted values, as k6 does for its trend stats.
func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}

	rank := p * float64(len(sorted)-1)
	lower := int(math.Floor(rank))
	upper := int(math.Ceil(rank))

	return sorted[lower] + (sorted[upper]-sorted[lower])*(rank-float64(lower))
}
