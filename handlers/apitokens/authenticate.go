package apitokens

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Authenticate lets through requests that send one of a user's API tokens in
// an Authorization: Bearer header, and gives others a 401. Handlers check the
// token's abilities with models.TokenCan.
type Authenticate struct{}

func (Authenticate) Handle(r *web.Request, next web.Next) *web.Response {
	token, err := current(r)
	if err != nil {
		return web.Fail(err)
	}

	if token != nil {
		r = r.WithContext(models.WithAccessToken(r.Context(), token))
	}

	return auth.Via(func(*web.Request) (*models.User, error) {
		if token == nil {
			return nil, nil
		}

		return token.User, nil
	}).Handle(r, next)
}

func current(r *web.Request) (*models.PersonalAccessToken, error) {
	plain := r.BearerToken()
	if plain == "" {
		return nil, nil
	}

	token, err := model.Query[models.PersonalAccessToken]().
		With("user").
		WhereEq("token", models.HashToken(plain)).
		First(r)
	switch {
	case db.IsNotFound(err):
		return nil, nil
	case err != nil:
		return nil, err
	case token.ExpiresAt != nil && !token.ExpiresAt.After(date.Now(r)), token.User == nil:
		return nil, nil
	}

	if err := model.Update(r, &token, db.Values{"last_used_at": date.Now(r)}); err != nil {
		return nil, err
	}

	return &token, nil
}
