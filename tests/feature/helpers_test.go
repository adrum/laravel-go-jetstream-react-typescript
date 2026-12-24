package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
)

func confirmedSession(client *laraveltest.Client) map[string]any {
	return map[string]any{"auth.password_confirmed_at": client.Now().Unix()}
}

// fresh reloads the user from the database.
func fresh(t *testing.T, client *laraveltest.Client, user *models.User) models.User {
	t.Helper()

	stored, err := model.Fresh(client.Context(), user)
	if err != nil {
		t.Fatal(err)
	}

	return stored
}

// @chisel-teams
// currentTeam loads the user's current team.
func currentTeam(t *testing.T, client *laraveltest.Client, user *models.User) models.Team {
	t.Helper()

	team, err := model.Find[models.Team](client.Context(), *fresh(t, client, user).CurrentTeamID)
	if err != nil {
		t.Fatal(err)
	}

	return team
}

// addMember adds the user to the team with the role.
func addMember(t *testing.T, client *laraveltest.Client, team *models.Team, user *models.User, role string) {
	t.Helper()

	if err := model.AttachWith(client.Context(), team, map[int64]db.Values{user.ID: {"role": role}}, "users"); err != nil {
		t.Fatal(err)
	}
}

// @end-chisel-teams
