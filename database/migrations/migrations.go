package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	// @chisel-2fa
	{Name: "0001_01_01_000003_add_two_factor_columns_to_users_table", Run: addTwoFactorColumnsToUsersTable},
	// @end-chisel-2fa
	// @chisel-api
	{Name: "0001_01_01_000004_create_personal_access_tokens_table", Run: createPersonalAccessTokensTable},
	// @end-chisel-api
	// @chisel-teams
	{Name: "0001_01_01_000005_create_teams_table", Run: createTeamsTable},
	{Name: "0001_01_01_000006_create_team_user_table", Run: createTeamUserTable},
	{Name: "0001_01_01_000007_create_team_invitations_table", Run: createTeamInvitationsTable},
	// @end-chisel-teams
}
