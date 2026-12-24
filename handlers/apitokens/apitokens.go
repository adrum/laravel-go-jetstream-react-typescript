package apitokens

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type token struct {
	models.PersonalAccessToken
	LastUsedAgo *string `json:"last_used_ago"`
}

type StoreToken struct {
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
}

func (f *StoreToken) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(255)))
}

type UpdateToken struct {
	Permissions []string `json:"permissions"`
}

func (f *UpdateToken) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Permissions, rule.List, rule.Each(rule.String)))
}

func Index(r *web.Request) *web.Response {
	list, err := model.Query[models.PersonalAccessToken]().
		WhereEq("user_id", r.User[models.User]().ID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	tokens := make([]token, 0, len(list))
	for _, t := range list {
		item := token{PersonalAccessToken: t}
		if t.LastUsedAt != nil {
			item.LastUsedAgo = new(date.ForHumans(r, *t.LastUsedAt))
		}

		tokens = append(tokens, item)
	}

	return inertia.Render("API/Index", inertia.Props{
		"tokens":               tokens,
		"availablePermissions": models.Permissions(),
		"defaultPermissions":   models.DefaultTokenPermissions,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreToken]()
	if err != nil {
		return web.Fail(err)
	}

	plain, hashed := models.NewPlainTextToken()

	t := models.PersonalAccessToken{
		UserID:    r.User[models.User]().ID,
		Name:      form.Name,
		Token:     hashed,
		Abilities: db.JSON[[]string]{V: models.ValidPermissions(form.Permissions)},
	}
	if err := model.Create(r, &t); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("flash", map[string]string{"token": plain})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateToken]()
	if err != nil {
		return web.Fail(err)
	}

	t, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, &t, db.Values{
		"abilities": db.JSON[[]string]{V: models.ValidPermissions(form.Permissions)},
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	t, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &t); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func find(r *web.Request) (models.PersonalAccessToken, error) {
	return model.Query[models.PersonalAccessToken]().
		WhereEq("user_id", r.User[models.User]().ID).
		FromRoute(r, "token")
}
