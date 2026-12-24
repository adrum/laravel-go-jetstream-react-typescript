package privacypolicy

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/support/markdown"
)

func Show(r *web.Request) *web.Response {
	policy, err := markdown.Render("policy.md")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("PrivacyPolicy", inertia.Props{"policy": policy})
}
