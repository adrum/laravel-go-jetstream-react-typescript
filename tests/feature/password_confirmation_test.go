package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheConfirmPasswordScreenRenders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/user/confirm-password").AssertOK().AssertInertia("Auth/ConfirmPassword")
}

func TestPasswordCanBeConfirmed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).GetJSON("/user/confirmed-password-status").AssertJSON(map[string]bool{"confirmed": false})

	client.ActingAs(&user).Post("/user/confirm-password", url.Values{"password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertValid()

	client.ActingAs(&user).GetJSON("/user/confirmed-password-status").AssertJSON(map[string]bool{"confirmed": true})
}

func TestPasswordCanBeConfirmedFromTheConfirmationModal(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PostJSON("/user/confirm-password", map[string]string{"password": "password"}).
		AssertStatus(201)

	client.ActingAs(&user).PostJSON("/user/confirm-password", map[string]string{"password": "wrong-password"}).
		AssertStatus(422).
		AssertJSONPath("errors.password.0", "The password is incorrect.")
}

func TestPasswordIsNotConfirmedWithAnInvalidPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/user/confirm-password", url.Values{"password": {"wrong-password"}}).
		AssertInvalid("password")

	client.ActingAs(&user).GetJSON("/user/confirmed-password-status").AssertJSON(map[string]bool{"confirmed": false})
}
