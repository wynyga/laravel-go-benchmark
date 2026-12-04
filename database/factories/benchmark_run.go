package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
	"app/support/benchmark"
)

var BenchmarkRun = factory.New(func(fake *factory.Faker) models.BenchmarkRun {
	return models.BenchmarkRun{
		Scenario:       "json",
		Status:         models.RunQueued,
		Config:         db.NewJSON(benchmark.Smoke),
		LaravelVersion: benchmark.FrameworkVersion(),
	}
})

func Running(_ *factory.Faker, run *models.BenchmarkRun) {
	run.Status = models.RunRunning
}

func Finished(_ *factory.Faker, run *models.BenchmarkRun) {
	run.Status = models.RunDone
}
