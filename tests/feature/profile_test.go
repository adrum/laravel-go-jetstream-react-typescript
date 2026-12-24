package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"

	"app/database/factories"
	"app/tests"
)

func TestTheProfilePageRenders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)

	client.ActingAs(&user).Get("/user/profile").AssertOK().
		AssertInertia("Profile/Show").
		AssertProp("auth.user.email", user.Email)
}

func TestProfileInformationCanBeUpdated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/user/profile").
		Put("/user/profile-information", url.Values{"name": {"Test Name"}, "email": {"test@example.com"}}).
		AssertRedirect("/user/profile").
		AssertValidIn("updateProfileInformation")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "Test Name", "email": "test@example.com"})
}

// @chisel-email-verification
func TestChangingTheEmailAddressRequiresVerifyingItAgain(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Put("/user/profile-information", url.Values{"name": {user.Name}, "email": {"new@example.com"}})

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email_verified_at": nil})
}

// @end-chisel-email-verification
func TestTheEmailAddressMustBeUnique(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&user).From("/user/profile").
		Put("/user/profile-information", url.Values{"name": {user.Name}, "email": {other.Email}}).
		AssertInvalidIn("updateProfileInformation", "email")
}

func TestPasswordCanBeUpdated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Put("/user/password", url.Values{
		"current_password":      {"password"},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertValidIn("updatePassword")

	if !hash.Check("new-password", fresh(t, client, &user).Password) {
		t.Fatal("the password was not updated")
	}
}

func TestTheCurrentPasswordMustBeCorrect(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/user/profile").Put("/user/password", url.Values{
		"current_password":      {"wrong-password"},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertInvalidIn("updatePassword", "current_password")

	if !hash.Check("password", fresh(t, client, &user).Password) {
		t.Fatal("the password changed")
	}
}

func TestNewPasswordsMustMatch(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/user/profile").Put("/user/password", url.Values{
		"current_password":      {"password"},
		"password":              {"new-password"},
		"password_confirmation": {"wrong-password"},
	}).AssertInvalidIn("updatePassword", "password")
}
