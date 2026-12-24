package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheLoginScreenRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("Auth/Login").AssertProp("canResetPassword", true)
}

func TestUsersCanAuthenticateUsingTheLoginScreen(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)
}

// @chisel-2fa
func TestUsersWithTwoFactorEnabledAreRedirectedToTheChallenge(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, factories.WithTwoFactor)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/two-factor-challenge").
		AssertSessionHas("login.id", user.ID).
		AssertGuest()
}

// @end-chisel-2fa
func TestUsersCanNotAuthenticateWithAnInvalidPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}}).
		AssertRedirect("/login").
		AssertInvalid("email").
		AssertGuest()
}

func TestUsersCanLogout(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticated()

	client.Post("/logout", nil).AssertRedirect("/").AssertGuest()
}

func TestUsersAreRateLimited(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for _, ip := range []string{"2001:db8::1", "2001:db8::2", "2001:db8::3", "2001:db8::4", "2001:db8::5"} {
		client.WithIP(ip).Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}}).
			AssertInvalidMessage("email", "These credentials do not match our records.")
	}

	credentials := url.Values{"email": {user.Email}, "password": {"password"}}
	client.WithIP("2001:db8:0:0:8000::6").Post("/login", credentials).
		AssertInvalidMessage("email", "Too many login attempts. Please try again later.").
		AssertGuest()

	client.WithIP("2001:db8:0:1:8000::6").Post("/login", credentials).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)
}
