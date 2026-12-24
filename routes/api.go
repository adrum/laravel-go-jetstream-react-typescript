package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/models"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	// @chisel-api
	route.Middleware(apitokens.Authenticate{}).Get("/user", user)
	// @end-chisel-api
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}

// @chisel-api
func user(r *web.Request) *web.Response {
	return web.JSON(r.User[models.User]())
}

// @end-chisel-api
