package migrations

import (
	"context"

	"go.laravel.com/schema"
	"go.laravel.com/session"
)

func createUsersTable(ctx context.Context) error {
	err := schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.Timestamp("email_verified_at").Nullable()
		table.String("password")
		table.RememberToken()
		// @chisel-teams
		table.ForeignID("current_team_id").Nullable()
		// @end-chisel-teams
		// @chisel-profile-photos
		table.String("profile_photo_path").Length(2048).Nullable()
		// @end-chisel-profile-photos
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return session.CreateTable(ctx)
}
