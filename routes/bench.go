package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/bench"
)

// Bench routes are Bare so load tests measure the endpoint, not session writes or CSRF checks...
func Bench(route *routing.Router, cfg *config.Config) {
	route.Get("/bench/plaintext", bench.Plaintext)
	route.Get("/bench/json", bench.JSON)
}
