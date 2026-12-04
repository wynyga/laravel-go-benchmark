package feature_test

import (
	"errors"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/processtest"

	"app/database/factories"
	"app/jobs"
	"app/tests"
)

const k6Summary = `{"total_requests":3,"avg_rps":1.5,"p50_ms":4,"p95_ms":5.8,"p99_ms":5.96,"error_rate":0,"dropped_iterations":1}` + "\n"

func TestRunningABenchmarkStoresTheSummaryAndPoints(t *testing.T) {
	client := tests.New(t)
	run := client.Create(factories.BenchmarkRun)
	output := k6Request(200, 4, false) +
		k6Request(700, 6, false) +
		k6Sample("dropped_iterations", 800, 1) +
		k6Request(1300, 2, false) +
		k6Summary
	processes := processtest.New(client).
		Respond("k6 version", processtest.Result{Output: "k6.exe v2.4.0 (commit/dd93959, go1.26.11, windows/amd64)\n"}).
		Respond("k6 run *", processtest.Result{Output: output}).
		PreventStrayProcesses()

	client.Attempt(jobs.RunBenchmark{RunID: run.ID}).AssertSucceeded()

	processes.AssertRanTimes("k6 version", 1)
	client.AssertDatabaseHas("benchmark_runs", db.Values{
		"id":                 run.ID,
		"status":             "done",
		"k6_version":         "v2.4.0",
		"total_requests":     3,
		"p95_ms":             5.8,
		"dropped_iterations": 1,
	})
	client.AssertDatabaseCount("benchmark_points", 2)
	client.AssertDatabaseHas("benchmark_points", db.Values{"run_id": run.ID, "second": 0, "rps": 2, "p50_ms": 5, "dropped": 1})
	client.AssertDatabaseHas("benchmark_points", db.Values{"run_id": run.ID, "second": 1, "rps": 1, "p50_ms": 2})
}

func TestARunWithoutASummaryFails(t *testing.T) {
	client := tests.New(t)
	run := client.Create(factories.BenchmarkRun)
	processtest.New(client).
		Respond("k6 version", processtest.Result{Output: "k6 v2.4.0\n"}).
		Respond("k6 run *", processtest.Result{Output: k6Request(200, 4, false)}).
		PreventStrayProcesses()

	client.Attempt(jobs.RunBenchmark{RunID: run.ID}).AssertFailed()

	client.AssertDatabaseCount("benchmark_points", 0)
}

func TestAFailingK6RunFailsTheJob(t *testing.T) {
	client := tests.New(t)
	run := client.Create(factories.BenchmarkRun)
	processtest.New(client).
		Respond("k6 version", processtest.Result{Output: "k6 v2.4.0\n"}).
		Respond("k6 run *", processtest.Result{ErrorOutput: "connection refused\n", ExitCode: 107}).
		PreventStrayProcesses()

	client.Attempt(jobs.RunBenchmark{RunID: run.ID}).AssertFailed()

	client.AssertDatabaseHas("benchmark_runs", db.Values{"id": run.ID, "status": "running"})
}

func TestAFailedJobMarksTheRunFailed(t *testing.T) {
	client := tests.New(t)
	run := client.Create(factories.BenchmarkRun.State(factories.Running))

	err := jobs.RunBenchmark{RunID: run.ID}.Failed(client.Context(), errors.New("k6 exited with 107"))
	if err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("benchmark_runs", db.Values{
		"id":     run.ID,
		"status": "failed",
		"error":  "k6 exited with 107",
	})
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}
