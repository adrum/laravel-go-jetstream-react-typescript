package currentuser

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type DeleteUser struct {
	Password string `json:"password"`
}

func (f *DeleteUser) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required,
		rule.Message(auth.CurrentPassword, "The password is incorrect.")))
}

func Destroy(r *web.Request) *web.Response {
	if _, err := r.Validate[DeleteUser](); err != nil {
		return web.Fail(err)
	}

	user, err := model.Fresh(r, r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteUser(r, &user); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return inertia.Location("/")
}
