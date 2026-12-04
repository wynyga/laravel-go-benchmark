package benchmarks

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
	"app/support/benchmark"
)

type StoreBenchmark struct {
	Scenario string `json:"scenario"`
}

func (f *StoreBenchmark) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Scenario, rule.Required, rule.In(benchmark.Keys()...)),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Benchmarks/Create", inertia.Props{
		"scenarios": benchmark.Scenarios,
		"preset":    benchmark.Smoke,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreBenchmark]()
	if err != nil {
		return web.Fail(err)
	}

	busy, err := model.Query[models.BenchmarkRun]().
		WhereIn("status", []models.RunStatus{models.RunQueued, models.RunRunning}).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if busy {
		return web.Invalid("scenario", "Another benchmark is still running. Wait for it to finish.")
	}

	run := models.BenchmarkRun{
		Scenario:       form.Scenario,
		Status:         models.RunQueued,
		Config:         db.NewJSON(benchmark.Smoke),
		LaravelVersion: benchmark.FrameworkVersion(),
	}
	if err := model.Create(r, &run); err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.RunBenchmark{RunID: run.ID}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("benchmarks.show", "benchmark", run.ID)
}

func Show(r *web.Request) *web.Response {
	run, err := model.FromRoute[models.BenchmarkRun](r, "benchmark")
	if err != nil {
		return web.Fail(err)
	}

	points, err := model.Query[models.BenchmarkPoint]().
		WhereEq("run_id", run.ID).
		OrderBy("second").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Benchmarks/Show", inertia.Props{"run": run, "points": points})
}
