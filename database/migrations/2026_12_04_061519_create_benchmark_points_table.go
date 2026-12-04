package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBenchmarkPointsTable(ctx context.Context) error {
	return schema.Create(ctx, "benchmark_points", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("run_id").References("benchmark_runs").CascadeOnDelete()
		table.Integer("second")
		table.BigInteger("rps")
		table.Double("p50_ms")
		table.Double("p95_ms")
		table.Double("p99_ms")
		table.Double("error_rate")
		table.BigInteger("dropped")
		table.BigInteger("vus")

		table.Unique("run_id", "second")
	})
}
