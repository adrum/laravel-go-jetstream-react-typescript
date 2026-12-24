package termsofservice

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/support/markdown"
)

func Show(r *web.Request) *web.Response {
	terms, err := markdown.Render("terms.md")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("TermsOfService", inertia.Props{"terms": terms})
}
