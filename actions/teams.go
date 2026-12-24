package actions

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// CreatePersonalTeam gives a new user a team of their own, named after their
// first name, and makes it their current team.
func CreatePersonalTeam(ctx context.Context, user *models.User) (*models.Team, error) {
	first, _, _ := strings.Cut(user.Name, " ")
	team := models.Team{UserID: user.ID, Name: first + "'s Team", PersonalTeam: true}
	if err := model.Create(ctx, &team); err != nil {
		return nil, err
	}

	if _, err := user.SwitchTeam(ctx, &team); err != nil {
		return nil, err
	}

	return &team, nil
}

// CreateTeam creates a team that the user owns and switches them to it.
func CreateTeam(ctx context.Context, user *models.User, name string) (*models.Team, error) {
	team := models.Team{UserID: user.ID, Name: name}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &team); err != nil {
			return err
		}

		_, err := user.SwitchTeam(ctx, &team)

		return err
	})
	if err != nil {
		return nil, err
	}

	return &team, nil
}

// AddTeamMember adds the user to the team with the role.
func AddTeamMember(ctx context.Context, team *models.Team, member *models.User, role string) error {
	return model.AttachWith(ctx, team, map[int64]db.Values{
		member.ID: {"role": nullable(role)},
	}, "users")
}

// DeleteTeam deletes the team along with its memberships and invitations.
func DeleteTeam(ctx context.Context, team *models.Team) error {
	return team.Purge(ctx)
}

func nullable(value string) any {
	if value == "" {
		return nil
	}

	return value
}
