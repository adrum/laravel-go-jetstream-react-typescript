package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/support/features"
	"app/tests"
)

func TestTeamMembersCanBeInvitedToTeam(t *testing.T) {
	if !features.TeamInvitations {
		t.Skip("Team invitations not enabled.")
	}

	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.UserWithPersonalTeam)
	team := currentTeam(t, client, &user)

	client.ActingAs(&user).Post(fmt.Sprintf("/teams/%d/members", team.ID), url.Values{
		"email": {"test@example.com"},
		"role":  {"admin"},
	}).AssertValidIn("addTeamMember")

	emails.AssertSent(func(m mails.TeamInvitation, email *mail.Email) bool {
		return email.HasTo("test@example.com") && m.AcceptURL != "" && strings.Contains(email.HTML, "Accept Invitation")
	})
	client.AssertDatabaseHas("team_invitations", db.Values{"team_id": team.ID, "email": "test@example.com", "role": "admin"})
}

func TestTeamMembersCantBeInvitedTwice(t *testing.T) {
	if !features.TeamInvitations {
		t.Skip("Team invitations not enabled.")
	}

	client := tests.New(t)
	mailtest.New(client)
	user := client.Create(factories.UserWithPersonalTeam)
	team := currentTeam(t, client, &user)
	invite := url.Values{"email": {"test@example.com"}, "role": {"admin"}}

	client.ActingAs(&user).Post(fmt.Sprintf("/teams/%d/members", team.ID), invite)
	client.ActingAs(&user).From("/teams").Post(fmt.Sprintf("/teams/%d/members", team.ID), invite).
		AssertInvalidIn("addTeamMember", "email")
}

func TestInvitationsNeedAValidRole(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)
	team := currentTeam(t, client, &user)

	client.ActingAs(&user).From("/teams").Post(fmt.Sprintf("/teams/%d/members", team.ID), url.Values{
		"email": {"test@example.com"},
		"role":  {"owner"},
	}).AssertInvalidIn("addTeamMember", "role")
}

func TestMembersOfTheTeamCantBeInvitedAgain(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)
	team := currentTeam(t, client, &user)
	member := client.Create(factories.User)
	addMember(t, client, &team, &member, "admin")

	client.ActingAs(&user).From("/teams").Post(fmt.Sprintf("/teams/%d/members", team.ID), url.Values{
		"email": {member.Email},
		"role":  {"admin"},
	}).AssertInvalidIn("addTeamMember", "email")
}

func TestTeamMemberInvitationsCanBeCancelled(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)
	team := currentTeam(t, client, &user)
	invitation := models.TeamInvitation{TeamID: team.ID, Email: "test@example.com", Role: new("admin")}
	if err := model.Create(client.Context(), &invitation); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Delete(fmt.Sprintf("/team-invitations/%d", invitation.ID))

	client.AssertModelMissing(&invitation)
}

func TestInvitationsCanBeAccepted(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.UserWithPersonalTeam)
	team := currentTeam(t, client, &owner)
	invited := client.Create(factories.UserWithPersonalTeam)
	invitation := models.TeamInvitation{TeamID: team.ID, Email: invited.Email, Role: new("editor")}
	if err := model.Create(client.Context(), &invitation); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&invited).Get(client.SignedRoute("team-invitations.accept", "invitation", invitation.ID)).
		AssertRedirect("/dashboard")

	client.AssertModelMissing(&invitation)
	client.AssertDatabaseHas("team_user", db.Values{"team_id": team.ID, "user_id": invited.ID, "role": "editor"})
}

func TestInvitationLinksMustBeSigned(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.UserWithPersonalTeam)
	team := currentTeam(t, client, &owner)
	invited := client.Create(factories.UserWithPersonalTeam)
	invitation := models.TeamInvitation{TeamID: team.ID, Email: invited.Email, Role: new("editor")}
	if err := model.Create(client.Context(), &invitation); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&invited).Get(fmt.Sprintf("/team-invitations/%d", invitation.ID)).AssertForbidden()
}

func TestUsersCanLeaveTeams(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)
	team := currentTeam(t, client, &user)
	other := client.Create(factories.User)
	addMember(t, client, &team, &other, "admin")

	client.ActingAs(&other).Delete(fmt.Sprintf("/teams/%d/members/%d", team.ID, other.ID)).AssertRedirect("/dashboard")

	client.AssertDatabaseMissing("team_user", db.Values{"team_id": team.ID})
}

func TestTeamOwnersCantLeaveTheirOwnTeam(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)
	team := currentTeam(t, client, &user)

	client.ActingAs(&user).From("/teams").Delete(fmt.Sprintf("/teams/%d/members/%d", team.ID, user.ID)).
		AssertInvalidIn("removeTeamMember", "team")

	client.AssertModelExists(&team)
}

func TestTeamMembersCanBeRemovedFromTeams(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)
	team := currentTeam(t, client, &user)
	other := client.Create(factories.User)
	addMember(t, client, &team, &other, "admin")

	client.ActingAs(&user).Delete(fmt.Sprintf("/teams/%d/members/%d", team.ID, other.ID))

	client.AssertDatabaseMissing("team_user", db.Values{"team_id": team.ID})
}

func TestOnlyTeamOwnerCanRemoveTeamMembers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)
	team := currentTeam(t, client, &user)
	other := client.Create(factories.User)
	addMember(t, client, &team, &other, "admin")

	client.ActingAs(&other).Delete(fmt.Sprintf("/teams/%d/members/%d", team.ID, user.ID)).AssertForbidden()
}

func TestTeamMemberRolesCanBeUpdated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)
	team := currentTeam(t, client, &user)
	other := client.Create(factories.User)
	addMember(t, client, &team, &other, "admin")

	client.ActingAs(&user).Put(fmt.Sprintf("/teams/%d/members/%d", team.ID, other.ID), url.Values{"role": {"editor"}})

	if ok, err := other.HasTeamRole(client.Context(), &team, "editor"); err != nil || !ok {
		t.Fatalf("the member's role wasn't updated to editor (%v)", err)
	}
}

func TestOnlyTeamOwnerCanUpdateTeamMemberRoles(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)
	team := currentTeam(t, client, &user)
	other := client.Create(factories.User)
	addMember(t, client, &team, &other, "admin")

	client.ActingAs(&other).Put(fmt.Sprintf("/teams/%d/members/%d", team.ID, other.ID), url.Values{"role": {"editor"}}).
		AssertForbidden()

	if ok, err := other.HasTeamRole(client.Context(), &team, "admin"); err != nil || !ok {
		t.Fatalf("the member's role changed (%v)", err)
	}
}

func TestTeamPermissionsFollowTheMembersRole(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithPersonalTeam)
	team := currentTeam(t, client, &user)
	editor := client.Create(factories.User)
	addMember(t, client, &team, &editor, "editor")

	for permission, want := range map[string]bool{"read": true, "update": true, "delete": false} {
		if got, err := editor.HasTeamPermission(client.Context(), &team, permission); err != nil || got != want {
			t.Errorf("HasTeamPermission(%q) = %v, want %v (%v)", permission, got, want, err)
		}
	}

	if ok, _ := user.HasTeamPermission(client.Context(), &team, "delete"); !ok {
		t.Error("the owner should have every permission")
	}
}
