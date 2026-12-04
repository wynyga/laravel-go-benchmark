package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/benchmarks"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Redirect("/", "/benchmarks/create")

	route.Resource("benchmarks", routing.Resource{
		Create: benchmarks.Create,
		Store:  benchmarks.Store,
		Show:   benchmarks.Show,
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
