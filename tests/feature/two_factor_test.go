package feature_test

import (
	"net/url"
	"slices"
	"testing"

	"github.com/pquerna/otp/totp"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheTwoFactorChallengeRedirectsToLoginWithoutAPendingLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/two-factor-challenge").AssertRedirect("/login")
}

func TestTheTwoFactorChallengeRenders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, factories.WithTwoFactor)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}})

	client.Get("/two-factor-challenge").AssertOK().AssertInertia("Auth/TwoFactorChallenge")
}

func TestUsersCanPassTheChallengeWithACode(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, factories.WithTwoFactor)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}})

	code, err := totp.GenerateCode(factories.TwoFactorSecret, client.Now())
	if err != nil {
		t.Fatal(err)
	}

	client.Post("/two-factor-challenge", url.Values{"code": {code}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user).
		AssertSessionMissing("login.id")
}

func TestUsersCanPassTheChallengeWithARecoveryCode(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, factories.WithTwoFactor)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}})

	client.Post("/two-factor-challenge", url.Values{"recovery_code": {"recovery-code-1"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)

	fresh, _ := model.Find[models.User](client.Context(), user.ID)
	for _, code := range fresh.TwoFactorRecoveryCodes.Value {
		if code == "recovery-code-1" {
			t.Fatal("the used recovery code was not replaced")
		}
	}
}

func TestAnInvalidCodeFailsTheChallenge(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, factories.WithTwoFactor)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}})

	client.Post("/two-factor-challenge", url.Values{"code": {"000000"}}).AssertInvalid("code").AssertGuest()
}

func TestTwoFactorAuthenticationCanBeEnabledAndConfirmed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	session := confirmedSession(client)

	client.ActingAs(&user).WithSession(session).From("/user/profile").
		Post("/user/two-factor-authentication", nil).
		AssertRedirect("/user/profile")

	// ActingAs keeps the struct it was given, so act as the updated user...
	user, _ = model.Find[models.User](client.Context(), user.ID)

	qr := client.ActingAs(&user).GetJSON("/user/two-factor-qr-code").AssertOK()
	if svg := qr.JSON[map[string]string]()["svg"]; len(svg) < 100 {
		t.Fatalf("expected an svg QR code, got %q", svg)
	}

	secret := client.ActingAs(&user).GetJSON("/user/two-factor-secret-key").AssertOK().
		JSON[map[string]string]()["secretKey"]

	client.ActingAs(&user).GetJSON("/user/two-factor-recovery-codes").AssertOK().AssertJSONCount("", 8)

	client.ActingAs(&user).From("/user/profile").
		Post("/user/confirmed-two-factor-authentication", url.Values{"code": {"000000"}}).
		AssertInvalidIn("confirmTwoFactorAuthentication", "code")

	code, _ := totp.GenerateCode(secret, client.Now())
	client.ActingAs(&user).From("/user/profile").
		Post("/user/confirmed-two-factor-authentication", url.Values{"code": {code}}).
		AssertRedirect("/user/profile").
		AssertValid()

	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "two_factor_confirmed_at": nil})
}

func TestTwoFactorAuthenticationCanBeDisabled(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, factories.WithTwoFactor)

	client.ActingAs(&user).WithSession(confirmedSession(client)).From("/user/profile").
		Delete("/user/two-factor-authentication").
		AssertRedirect("/user/profile")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "two_factor_secret": nil, "two_factor_confirmed_at": nil})
}

func TestTwoFactorManagementRequiresPasswordConfirmation(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/user/two-factor-authentication", nil).AssertRedirect("/user/confirm-password")
	client.ActingAs(&user).GetJSON("/user/two-factor-qr-code").AssertStatus(423)
}

func TestRecoveryCodesCanBeRegenerated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, factories.WithTwoFactor)

	client.ActingAs(&user).WithSession(confirmedSession(client)).Post("/user/two-factor-recovery-codes", nil)

	codes := fresh(t, client, &user).TwoFactorRecoveryCodes.Value
	if len(codes) != 8 || slices.Contains(codes, "recovery-code-1") {
		t.Fatalf("recovery codes = %v, want 8 new codes", codes)
	}
}

func TestTheProfilePageTurnsOffTwoFactorAuthenticationThatWasNeverConfirmed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, factories.WithTwoFactor, func(user *models.User) {
		user.TwoFactorConfirmedAt = nil
	})

	client.ActingAs(&user).WithSession(map[string]any{
		"two_factor_empty_at":      client.Now().Unix() - 60,
		"two_factor_confirming_at": client.Now().Unix() - 30,
	}).Get("/user/profile").AssertOK()

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "two_factor_secret": nil})
}
