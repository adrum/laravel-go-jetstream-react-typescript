package feature_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/support/features"
	"app/tests"
)

func createToken(t *testing.T, client *laraveltest.Client, user *models.User, abilities ...string) (models.PersonalAccessToken, string) {
	t.Helper()

	plain, hashed := models.NewPlainTextToken()
	token := models.PersonalAccessToken{
		UserID:    user.ID,
		Name:      "Test Token",
		Token:     hashed,
		Abilities: db.JSON[[]string]{V: abilities},
	}
	if err := model.Create(client.Context(), &token); err != nil {
		t.Fatal(err)
	}

	return token, plain
}

func tokensOf(t *testing.T, client *laraveltest.Client, user *models.User) []models.PersonalAccessToken {
	t.Helper()

	tokens, err := model.Query[models.PersonalAccessToken]().WhereEq("user_id", user.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return tokens
}

func TestTheAPITokensPageRenders(t *testing.T) {
	if !features.API {
		t.Skip("API support is not enabled.")
	}

	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)
	createToken(t, client, &user, "read")

	client.ActingAs(&user).Get("/user/api-tokens").AssertOK().
		AssertInertia("API/Index").
		AssertProp("tokens.0.name", "Test Token").
		AssertProp("availablePermissions", []any{"create", "delete", "read", "update"}).
		AssertProp("defaultPermissions", []any{"read"})
}

func TestAPITokensCanBeCreated(t *testing.T) {
	if !features.API {
		t.Skip("API support is not enabled.")
	}

	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)

	client.ActingAs(&user).From("/user/api-tokens").WithoutRedirects().PostJSON("/user/api-tokens", map[string]any{
		"name":        "Test Token",
		"permissions": []string{"read", "update"},
	})

	tokens := tokensOf(t, client, &user)
	if len(tokens) != 1 || tokens[0].Name != "Test Token" {
		t.Fatalf("tokens = %+v, want one Test Token", tokens)
	}
	if !tokens[0].Can("read") || tokens[0].Can("delete") {
		t.Fatalf("abilities = %v, want read and update", tokens[0].Abilities.V)
	}

	plain := client.ActingAs(&user).Get("/user/api-tokens").Prop[string]("jetstream.flash.token")
	if models.HashToken(plain) != tokens[0].Token {
		t.Fatalf("the new token wasn't flashed to the page: %v", plain)
	}
}

func TestAPITokenPermissionsCanBeUpdated(t *testing.T) {
	if !features.API {
		t.Skip("API support is not enabled.")
	}

	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)
	token, _ := createToken(t, client, &user, "create", "read")

	client.ActingAs(&user).PutJSON(fmt.Sprintf("/user/api-tokens/%d", token.ID), map[string]any{
		"name":        token.Name,
		"permissions": []string{"delete", "missing-permission"},
	})

	abilities := tokensOf(t, client, &user)[0].Abilities.V
	if !slices.Equal(abilities, []string{"delete"}) {
		t.Fatalf("abilities = %v, want [delete]", abilities)
	}
}

func TestAPITokensCanBeDeleted(t *testing.T) {
	if !features.API {
		t.Skip("API support is not enabled.")
	}

	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)
	token, _ := createToken(t, client, &user, "create", "read")

	client.ActingAs(&user).Delete(fmt.Sprintf("/user/api-tokens/%d", token.ID))

	if tokens := tokensOf(t, client, &user); len(tokens) != 0 {
		t.Fatalf("%d tokens remain, want none", len(tokens))
	}
}

func TestUsersCantChangeOtherUsersTokens(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	token, _ := createToken(t, client, &owner, "read")

	client.ActingAs(&other).Delete(fmt.Sprintf("/user/api-tokens/%d", token.ID)).AssertNotFound()
	client.AssertModelExists(&token)
}

func TestAPITokensAuthenticateAPIRequests(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token, plain := createToken(t, client, &user, "read")

	client.WithToken(plain).GetJSON("/api/user").AssertOK().AssertJSONPath("email", user.Email)

	client.AssertDatabaseMissing("personal_access_tokens", db.Values{"id": token.ID, "last_used_at": nil})
}

func TestAPIRequestsWithoutAValidTokenAreUnauthenticated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token, plain := createToken(t, client, &user, "read")

	client.GetJSON("/api/user").AssertUnauthorized()
	client.WithToken("not-a-token").GetJSON("/api/user").AssertUnauthorized()

	model.Update(client.Context(), &token, db.Values{"expires_at": client.Now().Add(-time.Minute)})
	client.WithToken(plain).GetJSON("/api/user").AssertUnauthorized()
}

// @chisel-teams
func TestTokenAbilitiesLimitTeamPermissions(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.UserWithPersonalTeam)
	team := currentTeam(t, client, &owner)
	admin := client.Create(factories.User)
	addMember(t, client, &team, &admin, "admin")
	token, _ := createToken(t, client, &admin, "read")

	ctx := models.WithAccessToken(client.Context(), &token)
	if ok, _ := admin.HasTeamPermission(ctx, &team, "read"); !ok {
		t.Error("the token holds read, so the admin should have it")
	}
	if ok, _ := admin.HasTeamPermission(ctx, &team, "delete"); ok {
		t.Error("the token lacks delete, so the admin shouldn't have it")
	}
}

// @end-chisel-teams
