package jobs

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/process"
	"go.laravel.com/queue"

	"app/models"
	"app/services"
	"app/support/benchmark"
)

// The longest run the form allows is 5 minutes; k6 gets a minute on top, the job another.
const (
	k6Timeout  = 6 * time.Minute
	jobTimeout = 7 * time.Minute
)

type RunBenchmark struct {
	RunID int64
}

func (RunBenchmark) JobOptions() queue.Options {
	return queue.Options{Timeout: jobTimeout}
}

func (j RunBenchmark) Handle(ctx context.Context) error {
	run, err := model.Find[models.BenchmarkRun](ctx, j.RunID)
	if err != nil {
		return err
	}

	bench := services.From(ctx).Bench

	version, err := process.Run(ctx, bench.K6Binary, "version")
	if err != nil {
		return fmt.Errorf("check k6: %w", err)
	}
	if err := version.EnsureSuccessful(); err != nil {
		return err
	}

	err = model.Update(ctx, &run, db.Values{
		"status":     models.RunRunning,
		"started_at": date.Now(ctx),
		"k6_version": benchmark.K6Version(version.Output),
	})
	if err != nil {
		return err
	}

	configPath, err := writeK6Config(ctx, run)
	if err != nil {
		return err
	}
	defer os.Remove(configPath)

	recorder := &benchmark.Recorder{}
	stderr := &tail{limit: 4096}

	res, err := process.Stdout(recorder).
		Stderr(stderr).
		Quietly().
		Timeout(k6Timeout).
		Run(ctx, bench.K6Binary,
			"run", "--quiet", "--no-usage-report", "--no-color",
			"--out", "json=-",
			"-e", "CONFIG="+configPath,
			"-e", "TARGET_URL="+bench.TargetURL,
			"k6/bench.js",
		)
	if err == nil {
		err = res.EnsureSuccessful()
	}
	if err != nil {
		return fmt.Errorf("run k6: %w\n%s", err, stderr)
	}

	summary, err := recorder.Summary()
	if err != nil {
		return err
	}

	points := recorder.Points()
	for i := range points {
		points[i].RunID = run.ID
	}
	if _, err := model.Upsert(ctx, points, []string{"run_id", "second"}); err != nil {
		return fmt.Errorf("save points: %w", err)
	}

	return model.Update(ctx, &run, db.Values{
		"status":             models.RunDone,
		"finished_at":        date.Now(ctx),
		"total_requests":     summary.TotalRequests,
		"avg_rps":            summary.AvgRPS,
		"p50_ms":             summary.P50Ms,
		"p95_ms":             summary.P95Ms,
		"p99_ms":             summary.P99Ms,
		"error_rate":         summary.ErrorRate,
		"dropped_iterations": summary.DroppedIterations,
	})
}

func (j RunBenchmark) Failed(ctx context.Context, err error) error {
	_, updateErr := model.Query[models.BenchmarkRun]().
		WhereEq("id", j.RunID).
		Update(ctx, db.Values{
			"status":      models.RunFailed,
			"finished_at": date.Now(ctx),
			"error":       err.Error(),
		})

	return updateErr
}

// tail keeps the end of k6's stderr, which can repeat a warning for every failed request...
type tail struct {
	limit int
	buf   []byte
}

func (t *tail) Write(p []byte) (int, error) {
	t.buf = append(t.buf, p...)
	if over := len(t.buf) - t.limit; over > 0 {
		t.buf = append([]byte(nil), t.buf[over:]...)
	}

	return len(p), nil
}

func (t *tail) String() string {
	return strings.TrimSpace(string(t.buf))
}

func writeK6Config(ctx context.Context, run models.BenchmarkRun) (string, error) {
	contents, err := benchmark.K6Config(run)
	if err != nil {
		return "", err
	}

	path := config.From(ctx).App.StoragePath("bench", "runs", fmt.Sprintf("%d.json", run.ID))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, contents, 0o644); err != nil {
		return "", err
	}

	return path, nil
}
