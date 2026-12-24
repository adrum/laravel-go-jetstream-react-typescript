package otherbrowsersessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type LogoutOtherBrowserSessions struct {
	Password string `json:"password"`
}

func (f *LogoutOtherBrowserSessions) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required,
		rule.Message(auth.CurrentPassword, "The password is incorrect.")))
}

func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[LogoutOtherBrowserSessions]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	r.Session().DestroyOtherSessions(r.User[models.User]().AuthIdentifier())

	return web.Back()
}
