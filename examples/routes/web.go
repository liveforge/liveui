package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/pages/buttons"
	"app/handlers/pages/dates"
	"app/handlers/pages/home"
	"app/handlers/pages/inputs"

	livelaravel "github.com/liveforge/laravel-go-liveview/laravel"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", livelaravel.Page(&home.Home{})).Name("home")
	route.Get("/buttons", livelaravel.Page(&buttons.Buttons{})).Name("buttons")
	route.Get("/inputs", livelaravel.Page(&inputs.Inputs{})).Name("inputs")
	route.Get("/dates", livelaravel.Page(&dates.Dates{})).Name("dates")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
