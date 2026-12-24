package profilephotos

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	if err := actions.DeleteProfilePhoto(r, r.User[models.User]()); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "profile-photo-deleted")
}
