package models

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type Team struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"user_id"`
	Name         string    `json:"name"`
	PersonalTeam bool      `json:"personal_team"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Owner           *User            `json:"owner,omitzero" model:"belongs_to,foreign_key=user_id"`
	Users           []TeamMember     `json:"users,omitzero" model:"belongs_to_many,table=team_user,parent_column=team_id,related_column=user_id"`
	TeamInvitations []TeamInvitation `json:"team_invitations,omitzero" model:"has_many"`
}

// Membership is a row of team_user: a member's role on a team.
type Membership struct {
	Role      *string   `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TeamMember is one of a team's members, with their membership.
type TeamMember struct {
	User
	Membership Membership `json:"membership" model:"join"`
}

// MarshalJSON nests the membership under the member's own fields.
func (m TeamMember) MarshalJSON() ([]byte, error) {
	return MergeJSON(m.User, map[string]any{"membership": m.Membership})
}

// HasUserWithEmail reports whether the team's owner or one of its members
// has the email address.
func (t *Team) HasUserWithEmail(ctx context.Context, email string) (bool, error) {
	email = strings.ToLower(email)

	owner, err := model.Query[User]().WhereEq("id", t.UserID).WhereEq("email", email).Exists(ctx)
	if err != nil || owner {
		return owner, err
	}

	return model.Query[User]().
		WhereEq("email", email).
		WhereIn("id", memberships(t).Select("user_id")).
		Exists(ctx)
}

// RemoveUser takes the user off the team, and clears their current team if
// it was this one.
func (t *Team) RemoveUser(ctx context.Context, user *User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if user.IsCurrentTeam(t) {
			if err := model.Update(ctx, user, db.Values{"current_team_id": nil}); err != nil {
				return err
			}
		}

		_, err := memberships(t).WhereEq("user_id", user.ID).Delete(ctx)

		return err
	})
}

// Purge deletes the team, its memberships, and its invitations, and clears
// it as anyone's current team.
func (t *Team) Purge(ctx context.Context) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		_, err := model.Query[User]().
			WhereEq("current_team_id", t.ID).
			Update(ctx, db.Values{"current_team_id": nil})
		if err != nil {
			return err
		}

		if _, err := memberships(t).Delete(ctx); err != nil {
			return err
		}

		return model.Delete(ctx, t)
	})
}

func memberships(team *Team) *db.Query {
	return db.Table("team_user").WhereEq("team_id", team.ID)
}

func found[M any](m *M, err error) (*M, error) {
	switch {
	case errors.Is(err, sql.ErrNoRows), db.IsNotFound(err):
		return nil, nil
	case err != nil:
		return nil, err
	}

	return m, nil
}
