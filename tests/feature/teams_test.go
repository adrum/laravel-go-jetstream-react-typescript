package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTeamsCanBeCreated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)

	client.ActingAs(&user).Post("/teams", url.Values{"name": {"Test Team"}}).AssertRedirect("/dashboard")

	count, _ := model.Query[models.Team]().WhereEq("user_id", user.ID).Count(client.Context())
	if count != 2 {
		t.Fatalf("the user owns %d teams, want 2", count)
	}

	team := currentTeam(t, client, &user)
	if team.Name != "Test Team" || team.PersonalTeam {
		t.Fatalf("the current team is %+v, want the new Test Team", team)
	}
}

func TestTheCreateTeamPageRenders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)

	client.ActingAs(&user).Get("/teams/create").AssertOK().AssertInertia("Teams/Create")
}

func TestTeamNamesAreRequired(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)

	client.ActingAs(&user).From("/teams/create").Post("/teams", url.Values{"name": {""}}).
		AssertInvalidIn("createTeam", "name")
}

func TestTheTeamSettingsPageRenders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)
	team := currentTeam(t, client, &user)
	member := client.Create(factories.User)
	addMember(t, client, &team, &member, "editor")

	client.ActingAs(&user).Get("/teams/"+strconv.FormatInt(team.ID, 10)).AssertOK().
		AssertInertia("Teams/Show").
		AssertProp("team.owner.id", float64(user.ID)).
		AssertProp("team.users.0.id", float64(member.ID)).
		AssertProp("team.users.0.membership.role", "editor").
		AssertProp("permissions.canUpdateTeam", true).
		AssertProp("availableRoles.0.key", "admin")
}

func TestOnlyMembersMayViewATeam(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.UserWithPersonalTeam)
	stranger := client.Create(factories.UserWithPersonalTeam)
	team := currentTeam(t, client, &owner)

	client.ActingAs(&stranger).Get("/teams/" + strconv.FormatInt(team.ID, 10)).AssertForbidden()
}

func TestTeamNamesCanBeUpdated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)
	team := currentTeam(t, client, &user)

	client.ActingAs(&user).Put("/teams/"+strconv.FormatInt(team.ID, 10), url.Values{"name": {"Test Team"}})

	client.AssertDatabaseHas("teams", db.Values{"id": team.ID, "name": "Test Team"})
	client.AssertDatabaseCount("teams", 1)
}

func TestOnlyTheOwnerMayUpdateTheTeamName(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.UserWithPersonalTeam)
	team := currentTeam(t, client, &owner)
	member := client.Create(factories.User)
	addMember(t, client, &team, &member, "admin")

	client.ActingAs(&member).Put("/teams/"+strconv.FormatInt(team.ID, 10), url.Values{"name": {"Test Team"}}).
		AssertForbidden()
}

func TestTeamsCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)
	team := client.Create(factories.Team, func(team *models.Team) { team.UserID = user.ID })
	member := client.Create(factories.User)
	addMember(t, client, &team, &member, "test-role")

	client.ActingAs(&user).Delete("/teams/" + strconv.FormatInt(team.ID, 10)).AssertRedirect("/dashboard")

	client.AssertModelMissing(&team)
	client.AssertDatabaseMissing("team_user", db.Values{"user_id": member.ID})
}

func TestPersonalTeamsCantBeDeleted(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)
	team := currentTeam(t, client, &user)

	client.ActingAs(&user).From("/teams/"+strconv.FormatInt(team.ID, 10)).
		Delete("/teams/"+strconv.FormatInt(team.ID, 10)).
		AssertInvalidIn("deleteTeam", "team")

	client.AssertModelExists(&team)
}

func TestUsersCanSwitchTeams(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)
	other := client.Create(factories.Team)
	addMember(t, client, &other, &user, "editor")

	client.ActingAs(&user).Put("/current-team", url.Values{"team_id": {strconv.FormatInt(other.ID, 10)}}).
		AssertRedirect("/dashboard")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "current_team_id": other.ID})
}

func TestUsersCantSwitchToTeamsTheyDontBelongTo(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)
	other := client.Create(factories.Team)

	client.ActingAs(&user).Put("/current-team", url.Values{"team_id": {strconv.FormatInt(other.ID, 10)}}).
		AssertForbidden()
}

func TestEveryPageSharesTheUsersTeams(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)
	other := client.Create(factories.Team, func(team *models.Team) { team.Name = "Acme" })
	addMember(t, client, &other, &user, "editor")

	client.ActingAs(&user).Get("/dashboard").AssertOK().
		AssertProp("auth.user.current_team.personal_team", true).
		AssertProp("auth.user.all_teams.0.name", "Acme").
		AssertProp("jetstream.canCreateTeams", true).
		AssertProp("jetstream.hasTeamFeatures", true)
}
