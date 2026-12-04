package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/tests"
)

func TestTheNewBenchmarkPageListsTheScenarios(t *testing.T) {
	client := tests.New(t)

	client.Get("/benchmarks/create").
		AssertOK().
		AssertInertia("Benchmarks/Create").
		AssertProp("scenarios.1.key", "json")
}

func TestStartingABenchmarkQueuesARun(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)

	client.Post("/benchmarks", url.Values{"scenario": {"json"}}).
		AssertRedirectContains("/benchmarks/")

	client.AssertDatabaseHas("benchmark_runs", db.Values{
		"scenario": "json",
		"status":   "queued",
	})

	queued.AssertPushedTimes[jobs.RunBenchmark](1)
}

func TestAnUnknownScenarioIsRejected(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)

	client.Post("/benchmarks", url.Values{"scenario": {"https://example.com"}}).
		AssertInvalid("scenario")

	client.AssertDatabaseCount("benchmark_runs", 0)
	queued.AssertNothingPushed()
}

func TestOnlyOneBenchmarkRunsAtATime(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	client.Create(factories.BenchmarkRun.State(factories.Running))

	client.Post("/benchmarks", url.Values{"scenario": {"plaintext"}}).
		AssertInvalid("scenario")

	client.AssertDatabaseCount("benchmark_runs", 1)
	queued.AssertNothingPushed()
}

func TestAFinishedRunDoesNotBlockTheNextOne(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	client.Create(factories.BenchmarkRun.State(factories.Finished))

	client.Post("/benchmarks", url.Values{"scenario": {"plaintext"}}).
		AssertRedirectContains("/benchmarks/")

	client.AssertDatabaseCount("benchmark_runs", 2)
}

func TestARunPageShowsTheRun(t *testing.T) {
	client := tests.New(t)
	run := client.Create(factories.BenchmarkRun)

	client.Get("/benchmarks/"+itoa(run.ID)).
		AssertOK().
		AssertInertia("Benchmarks/Show").
		AssertProp("run.scenario", "json").
		AssertProp("run.status", "queued")
}
