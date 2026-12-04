package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBenchmarkRunsTable(ctx context.Context) error {
	return schema.Create(ctx, "benchmark_runs", func(table *schema.Blueprint) {
		table.ID()
		table.String("scenario")
		table.String("status").Index()
		table.JSONB("config")
		table.Timestamp("started_at").Nullable()
		table.Timestamp("finished_at").Nullable()
		table.Text("error").Nullable()

		table.BigInteger("total_requests").Nullable()
		table.Double("avg_rps").Nullable()
		table.Double("p50_ms").Nullable()
		table.Double("p95_ms").Nullable()
		table.Double("p99_ms").Nullable()
		table.Double("error_rate").Nullable()
		table.BigInteger("dropped_iterations").Nullable()

		table.String("laravel_version")
		table.String("k6_version").Nullable()
		table.Timestamps()
	})
}
