package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// DeleteUser deletes the user along with the teams they own, their
// memberships of other teams, and their API tokens.
func DeleteUser(ctx context.Context, user *models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		// @chisel-teams
		if err := deleteTeams(ctx, user); err != nil {
			return err
		}

		// @end-chisel-teams
		// @chisel-profile-photos
		if err := DeleteProfilePhoto(ctx, user); err != nil {
			return err
		}

		// @end-chisel-profile-photos
		// @chisel-api
		if _, err := model.Query[models.PersonalAccessToken]().WhereEq("user_id", user.ID).Delete(ctx); err != nil {
			return err
		}

		// @end-chisel-api
		return model.Delete(ctx, user)
	})
}

// @chisel-teams
func deleteTeams(ctx context.Context, user *models.User) error {
	if _, err := db.Table("team_user").WhereEq("user_id", user.ID).Delete(ctx); err != nil {
		return err
	}

	owned, err := model.Query[models.Team]().WhereEq("user_id", user.ID).Get(ctx)
	if err != nil {
		return err
	}

	for _, team := range owned {
		if err := DeleteTeam(ctx, &team); err != nil {
			return err
		}
	}

	return nil
}

// @end-chisel-teams
