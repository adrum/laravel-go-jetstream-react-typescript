package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func ViewTeam(team *models.Team) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		belongs, err := user.BelongsToTeam(ctx, team)
		if err != nil {
			return err
		}

		return auth.Allow(belongs)
	}
}

func CreateTeam() auth.Ability[models.User] {
	return func(context.Context, *models.User) error {
		return nil
	}
}

func UpdateTeam(team *models.Team) auth.Ability[models.User] {
	return ownsTeam(team)
}

func AddTeamMember(team *models.Team) auth.Ability[models.User] {
	return ownsTeam(team)
}

func UpdateTeamMember(team *models.Team) auth.Ability[models.User] {
	return ownsTeam(team)
}

func RemoveTeamMember(team *models.Team) auth.Ability[models.User] {
	return ownsTeam(team)
}

func DeleteTeam(team *models.Team) auth.Ability[models.User] {
	return ownsTeam(team)
}

func ownsTeam(team *models.Team) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.OwnsTeam(team))
	}
}
