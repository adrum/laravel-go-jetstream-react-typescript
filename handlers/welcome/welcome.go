package welcome

import (
	"runtime"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/support/features"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Welcome", inertia.Props{
		"canLogin": true,
		// @chisel-registration
		"canRegister": features.Registration,
		// @end-chisel-registration
		"laravelVersion": laravel.Version,
		"goVersion":      strings.TrimPrefix(runtime.Version(), "go"),
	})
}
