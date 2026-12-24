package profileinformation

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/features"
)

type UpdateProfileInformation struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
	// @chisel-profile-photos
	Photo *web.Upload `json:"photo"`
	// @end-chisel-profile-photos
}

func (f *UpdateProfileInformation) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email,
			rule.Required,
			rule.Email,
			rule.Max(255),
			model.Unique[models.User]().Ignore(r.User[models.User]()),
		),
		// @chisel-profile-photos
		rule.Field(&f.Photo, rule.Mimes("jpg", "jpeg", "png"), rule.Max(1024)),
		// @end-chisel-profile-photos
	), nil
}

func Update(r *web.Request) *web.Response {
	form, err := r.ValidateIn[UpdateProfileInformation]("updateProfileInformation")
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()

	// @chisel-profile-photos
	if form.Photo != nil {
		if err := actions.UpdateProfilePhoto(r, user, form.Photo); err != nil {
			return web.Fail(err)
		}
	}

	// @end-chisel-profile-photos
	values := db.Values{"name": form.Name, "email": form.Email}

	// @chisel-email-verification
	emailChanged := form.Email != user.Email && features.EmailVerification
	if emailChanged {
		values["email_verified_at"] = nil
	}

	// @end-chisel-email-verification

	if err := model.Update(r, user, values); err != nil {
		return web.Fail(err)
	}

	// @chisel-email-verification
	if emailChanged {
		if err := auth.SendVerificationLink(r, user); err != nil {
			return web.Fail(err)
		}
	}

	// @end-chisel-email-verification
	return web.Back().With("status", "profile-information-updated")
}
