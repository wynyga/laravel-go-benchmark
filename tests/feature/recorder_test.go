package feature_test

import (
	"fmt"
	"slices"
	"testing"

	"app/support/benchmark"
)

// k6Sample writes one line of k6's `--out json=-` output, `ms` milliseconds after 10:00:00.
func k6Sample(metric string, ms int, value float64) string {
	return fmt.Sprintf(
		`{"metric":%q,"type":"Point","data":{"time":"2026-12-04T10:00:%02d.%03d+07:00","value":%g,"tags":{"status":"200"}}}`+"\n",
		metric, ms/1000, ms%1000, value,
	)
}

func k6Request(ms int, duration float64, failed bool) string {
	failure := 0.0
	if failed {
		failure = 1
	}

	return k6Sample("http_reqs", ms, 1) +
		k6Sample("http_req_waiting", ms, duration) +
		k6Sample("http_req_duration", ms, duration) +
		k6Sample("http_req_failed", ms, failure)
}

func TestTheRecorderFoldsSamplesIntoSeconds(t *testing.T) {
	output := `{"type":"Metric","data":{"name":"http_reqs","type":"counter"},"metric":"http_reqs"}` + "\n" +
		k6Sample("vus", 0, 4) +
		k6Request(100, 10, false) +
		k6Request(400, 20, false) +
		k6Request(900, 30, true) +
		k6Sample("dropped_iterations", 950, 2) +
		k6Request(2100, 5, false) +
		k6Sample("vus", 2200, 6) +
		`{"total_requests":4,"avg_rps":1.9,"p50_ms":15,"p95_ms":28.5,"p99_ms":29.7,"error_rate":0.25,"dropped_iterations":2}` + "\n"

	recorder := &benchmark.Recorder{}
	for chunk := range slices.Chunk([]byte(output), 37) {
		// Output arrives cut anywhere, not on line breaks...
		if _, err := recorder.Write(chunk); err != nil {
			t.Fatal(err)
		}
	}

	summary, err := recorder.Summary()
	if err != nil {
		t.Fatal(err)
	}
	if summary.TotalRequests != 4 || summary.DroppedIterations != 2 {
		t.Fatalf("summary = %+v", summary)
	}

	points := recorder.Points()
	if len(points) != 3 {
		t.Fatalf("got %d points, want 3: %+v", len(points), points)
	}

	first := points[0]
	if first.RPS != 3 || first.P50Ms != 20 || first.Dropped != 2 || first.VUs != 4 {
		t.Errorf("second 0 = %+v", first)
	}
	if first.ErrorRate < 0.333 || first.ErrorRate > 0.334 {
		t.Errorf("second 0 error rate = %v, want 1/3", first.ErrorRate)
	}
	if points[1].RPS != 0 || points[1].VUs != 4 {
		t.Errorf("second 1 should be empty and keep the last VU count: %+v", points[1])
	}
	if points[2].RPS != 1 || points[2].P99Ms != 5 || points[2].VUs != 6 {
		t.Errorf("second 2 = %+v", points[2])
	}

	var total int64
	for _, point := range points {
		total += point.RPS
	}
	if total != summary.TotalRequests {
		t.Errorf("points add up to %d requests, summary says %d", total, summary.TotalRequests)
	}
}

func TestTheRecorderNeedsASummary(t *testing.T) {
	recorder := &benchmark.Recorder{}
	if _, err := recorder.Write([]byte(k6Request(100, 10, false))); err != nil {
		t.Fatal(err)
	}

	if _, err := recorder.Summary(); err == nil {
		t.Fatal("expected an error when k6 printed no summary")
	}
}
