package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTeamsTable(ctx context.Context) error {
	return schema.Create(ctx, "teams", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Index()
		table.String("name")
		table.Boolean("personal_team")
		table.Timestamps()
	})
}
