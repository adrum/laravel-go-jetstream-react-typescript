package feature_test

import (
	"fmt"
	"testing"

	passkeys "github.com/WendellAdriel/laravel-go-passkeys"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func createPasskey(t *testing.T, client *laraveltest.Client, user *models.User) passkeys.Passkey {
	t.Helper()

	passkey := passkeys.Passkey{
		UserID:       user.ID,
		Name:         "MacBook Pro",
		CredentialID: "credential-id",
		Credential: db.JSON[passkeys.Credential]{V: passkeys.Credential{
			ID:         []byte("credential-id"),
			Type:       "public-key",
			AAGUID:     "bada5566-a7aa-401f-bd96-45619a55120d",
			PublicKey:  []byte("key"),
			UserHandle: []byte("handle"),
		}},
	}
	if err := model.Create(client.Context(), &passkey); err != nil {
		t.Fatal(err)
	}

	return passkey
}

func TestTheProfilePageSharesPasskeyState(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)

	client.ActingAs(&user).Get("/user/profile").AssertOK().
		AssertInertia("Profile/Show").
		AssertProp("canManagePasskeys", true).
		AssertProp("passkeys", []any{})
}

func TestTheProfilePageListsTheUsersPasskeys(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)
	createPasskey(t, client, &user)

	client.ActingAs(&user).Get("/user/profile").AssertOK().
		AssertProp("passkeys.0.name", "MacBook Pro").
		AssertProp("passkeys.0.authenticator", "1Password").
		AssertProp("passkeys.0.authenticator_icon_light", passkeys.AuthenticatorIcon("bada5566-a7aa-401f-bd96-45619a55120d", "light")).
		AssertProp("passkeys.0.authenticator_icon_dark", passkeys.AuthenticatorIcon("bada5566-a7aa-401f-bd96-45619a55120d", "dark")).
		AssertPropMissing("passkeys.0.credential")
}

func TestPasskeysCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)
	passkey := createPasskey(t, client, &user)

	client.ActingAs(&user).WithSession(confirmedSession(client)).From("/user/profile").
		Delete(fmt.Sprintf("/user/passkeys/%d", passkey.ID)).
		AssertValid()

	client.AssertModelMissing(&passkey)
}

func TestPasskeyManagementRequiresAConfirmedPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)

	client.ActingAs(&user).Get("/user/passkeys/options").AssertRedirect("/user/confirm-password")
}

func TestPasskeysAreDeletedWithTheUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)
	passkey := createPasskey(t, client, &user)

	if err := model.Delete(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.AssertModelMissing(&passkey)
}
