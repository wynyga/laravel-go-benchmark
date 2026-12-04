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

const k6Summary = `{"total_requests":104,"avg_rps":34.8,"p50_ms":1.2,"p95_ms":5.4,"p99_ms":8.2,"error_rate":0,"dropped_iterations":3}` + "\n"

func TestRunningABenchmarkStoresTheK6Summary(t *testing.T) {
	client := tests.New(t)
	run := client.Create(factories.BenchmarkRun)
	processes := processtest.New(client).
		Respond("k6 version", processtest.Result{Output: "k6.exe v2.4.0 (commit/dd93959, go1.26.11, windows/amd64)\n"}).
		Respond("k6 run *", processtest.Result{Output: k6Summary}).
		PreventStrayProcesses()

	client.Attempt(jobs.RunBenchmark{RunID: run.ID}).AssertSucceeded()

	processes.AssertRanTimes("k6 version", 1)
	client.AssertDatabaseHas("benchmark_runs", db.Values{
		"id":                 run.ID,
		"status":             "done",
		"k6_version":         "v2.4.0",
		"total_requests":     104,
		"p95_ms":             5.4,
		"dropped_iterations": 3,
	})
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
