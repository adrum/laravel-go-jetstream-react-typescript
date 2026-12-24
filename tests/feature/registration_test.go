package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/support/features"
	"app/tests"
)

func TestTheRegistrationScreenRenders(t *testing.T) {
	if !features.Registration {
		t.Skip("Registration support is not enabled.")
	}

	client := tests.New(t)

	client.Get("/register").AssertOK().AssertInertia("Auth/Register")
}

func TestNewUsersCanRegister(t *testing.T) {
	if !features.Registration {
		t.Skip("Registration support is not enabled.")
	}

	client := tests.New(t)
	// @chisel-email-verification
	emails := mailtest.New(client)
	// @end-chisel-email-verification

	client.Post("/register", url.Values{
		"name":                  {"Test User"},
		"email":                 {"Test@Example.com"},
		"password":              {"password"},
		"password_confirmation": {"password"},
		// @chisel-terms
		"terms": {strconv.FormatBool(features.TermsAndPrivacyPolicy)},
		// @end-chisel-terms
	}).AssertRedirect("/dashboard").AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"email": "test@example.com"})
	// @chisel-teams
	client.AssertDatabaseHas("teams", db.Values{"name": "Test's Team", "personal_team": true})
	// @end-chisel-teams

	// @chisel-email-verification
	if sent := emails.Queued[auth.VerificationEmail](); len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}
	// @end-chisel-email-verification
}

func TestRegistrationRequiresAConfirmedPassword(t *testing.T) {
	if !features.Registration {
		t.Skip("Registration support is not enabled.")
	}

	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Test User"},
		"email":                 {"test@example.com"},
		"password":              {"password"},
		"password_confirmation": {"different"},
	}).AssertInvalid("password").AssertGuest()
}

func TestTheRegistrationScreenIsMissingWhenRegistrationIsDisabled(t *testing.T) {
	if features.Registration {
		t.Skip("Registration support is enabled.")
	}

	client := tests.New(t)

	client.Get("/register").AssertNotFound()
}
