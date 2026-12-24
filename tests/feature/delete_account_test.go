package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/support/features"
	"app/tests"
)

func TestUserAccountsCanBeDeleted(t *testing.T) {
	if !features.AccountDeletion {
		t.Skip("Account deletion is not enabled.")
	}

	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}})

	client.Post("/user", url.Values{"_method": {"DELETE"}, "password": {"password"}}).AssertGuest()

	client.AssertModelMissing(&user)
	// @chisel-teams
	client.AssertDatabaseMissing("teams", db.Values{"user_id": user.ID})
	// @end-chisel-teams
}

func TestTheCorrectPasswordMustBeProvidedBeforeAnAccountCanBeDeleted(t *testing.T) {
	if !features.AccountDeletion {
		t.Skip("Account deletion is not enabled.")
	}

	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/user/profile").
		Post("/user", url.Values{"_method": {"DELETE"}, "password": {"wrong-password"}}).
		AssertInvalid("password")

	client.AssertModelExists(&user)
}
