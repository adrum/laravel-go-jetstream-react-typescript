package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestOtherBrowserSessionsCanBeLoggedOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/user/profile").
		Post("/user/other-browser-sessions", url.Values{"_method": {"DELETE"}, "password": {"password"}}).
		AssertRedirect("/user/profile").
		AssertValid()
}

func TestTheCorrectPasswordIsRequiredToLogOutOtherBrowserSessions(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/user/profile").
		Post("/user/other-browser-sessions", url.Values{"_method": {"DELETE"}, "password": {"wrong-password"}}).
		AssertInvalid("password")
}

func TestTheProfilePageListsBrowserSessions(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/user/profile").AssertOK().AssertProp("sessions", []any{})
}
