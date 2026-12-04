package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Bench Bench
}

type Bench struct {
	K6Binary  string
	TargetURL string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Bench: Bench{
			K6Binary:  env.String("K6_BINARY", "k6"),
			TargetURL: env.String("BENCH_TARGET_URL", "http://127.0.0.1:8001"),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
