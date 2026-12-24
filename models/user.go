package models

import (
	"context"
	"encoding/json"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	// @chisel-2fa
	TwoFactorSecret        *crypt.Encrypted[string]   `json:"-"`
	TwoFactorRecoveryCodes *crypt.Encrypted[[]string] `json:"-"`
	TwoFactorConfirmedAt   *time.Time                 `json:"-"`
	// @end-chisel-2fa
	// @chisel-teams
	CurrentTeamID *int64 `json:"current_team_id"`
	// @end-chisel-teams
	// @chisel-profile-photos
	ProfilePhotoPath *string `json:"profile_photo_path"`
	// @end-chisel-profile-photos
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	// @chisel-teams

	CurrentTeam *Team  `json:"current_team,omitzero" model:"belongs_to,foreign_key=current_team_id"`
	OwnedTeams  []Team `json:"owned_teams,omitzero" model:"has_many"`
	Teams       []Team `json:"teams,omitzero" model:"belongs_to_many,table=team_user"`
	// @end-chisel-teams
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func (u User) HasVerifiedEmail() bool {
	return u.EmailVerifiedAt != nil
}

func (u User) EmailForVerification() string {
	return u.Email
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

// @chisel-2fa
func (u User) HasEnabledTwoFactor() bool {
	return u.TwoFactorSecret != nil && u.TwoFactorConfirmedAt != nil
}

// @end-chisel-2fa
// @chisel-profile-photos
// ProfilePhotoURL returns the URL of the user's uploaded photo on the public
// disk, or an avatar made from their initials when they haven't uploaded one.
func (u User) ProfilePhotoURL() string {
	if u.ProfilePhotoPath != nil && *u.ProfilePhotoPath != "" {
		return "/storage/" + *u.ProfilePhotoPath
	}

	var initials []string
	for word := range strings.FieldsSeq(u.Name) {
		initials = append(initials, string([]rune(word)[:1]))
	}

	return "https://ui-avatars.com/api/?name=" + url.QueryEscape(strings.Join(initials, " ")) +
		"&color=7F9CF5&background=EBF4FF"
}

// MarshalJSON adds the profile_photo_url that the frontend shows to every
// user it receives.
func (u User) MarshalJSON() ([]byte, error) {
	type fields User

	return json.Marshal(struct {
		fields
		ProfilePhotoURL string `json:"profile_photo_url"`
	}{fields(u), u.ProfilePhotoURL()})
}

// @end-chisel-profile-photos
// @chisel-teams
// OwnsTeam reports whether the user created the team.
func (u *User) OwnsTeam(team *Team) bool {
	return team != nil && u.ID == team.UserID
}

// BelongsToTeam reports whether the user owns the team or is one of its
// members.
func (u *User) BelongsToTeam(ctx context.Context, team *Team) (bool, error) {
	if team == nil {
		return false, nil
	}
	if u.OwnsTeam(team) {
		return true, nil
	}

	return memberships(team).WhereEq("user_id", u.ID).Exists(ctx)
}

// PersonalTeam returns the team that was made for the user when they
// registered.
func (u *User) PersonalTeam(ctx context.Context) (*Team, error) {
	team, err := model.Query[Team]().WhereEq("user_id", u.ID).WhereEq("personal_team", true).First(ctx)

	return found(&team, err)
}

// SwitchTeam makes the team the user's current team, if they belong to it.
func (u *User) SwitchTeam(ctx context.Context, team *Team) (bool, error) {
	belongs, err := u.BelongsToTeam(ctx, team)
	if err != nil || !belongs {
		return false, err
	}

	if err := model.Update(ctx, u, db.Values{"current_team_id": team.ID}); err != nil {
		return false, err
	}

	u.CurrentTeam = team

	return true, nil
}

// LoadCurrentTeam loads the user's current team into CurrentTeam, switching
// them to their personal team when they have no current team.
func (u *User) LoadCurrentTeam(ctx context.Context) (*Team, error) {
	if u.CurrentTeamID == nil {
		personal, err := u.PersonalTeam(ctx)
		if err != nil || personal == nil {
			return nil, err
		}

		if _, err := u.SwitchTeam(ctx, personal); err != nil {
			return nil, err
		}

		return personal, nil
	}

	team, err := model.Query[Team]().Find(ctx, *u.CurrentTeamID)
	current, err := found(&team, err)
	if err != nil {
		return nil, err
	}

	u.CurrentTeam = current

	return current, nil
}

// IsCurrentTeam reports whether the team is the user's current team.
func (u *User) IsCurrentTeam(team *Team) bool {
	return u.CurrentTeamID != nil && *u.CurrentTeamID == team.ID
}

// AllTeams returns the teams the user owns or belongs to, sorted by name.
func (u *User) AllTeams(ctx context.Context) ([]Team, error) {
	teams, err := model.Query[Team]().
		WhereGroup(func(q *model.Builder[Team]) *model.Builder[Team] {
			return q.WhereEq("user_id", u.ID).
				OrWhereGroup(func(q *model.Builder[Team]) *model.Builder[Team] {
					return q.WhereIn("id", db.Table("team_user").Select("team_id").WhereEq("user_id", u.ID))
				})
		}).
		OrderBy("name").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	return teams, nil
}

// TeamRole returns the user's role on the team, or nil if they don't belong
// to it or their role no longer exists.
func (u *User) TeamRole(ctx context.Context, team *Team) (*Role, error) {
	if u.OwnsTeam(team) {
		return &OwnerRole, nil
	}

	role, err := memberships(team).WhereEq("user_id", u.ID).Value[*string](ctx, "role")
	switch {
	case db.IsNotFound(err):
		return nil, nil
	case err != nil || role == nil:
		return nil, err
	}

	return FindRole(*role), nil
}

// HasTeamRole reports whether the user holds the role on the team. Owners
// hold every role.
func (u *User) HasTeamRole(ctx context.Context, team *Team, key string) (bool, error) {
	if u.OwnsTeam(team) {
		return true, nil
	}

	role, err := u.TeamRole(ctx, team)

	return role != nil && role.Key == key, err
}

// TeamPermissions returns the permissions the user's role grants on the team.
func (u *User) TeamPermissions(ctx context.Context, team *Team) ([]string, error) {
	role, err := u.TeamRole(ctx, team)
	if err != nil || role == nil {
		return []string{}, err
	}

	return role.Permissions, nil
}

// HasTeamPermission reports whether the user's role on the team grants the
// permission. A request authenticated with an API token also needs the
// token to hold the permission.
func (u *User) HasTeamPermission(ctx context.Context, team *Team, permission string) (bool, error) {
	if u.OwnsTeam(team) {
		return true, nil
	}

	// @chisel-api
	if !TokenCan(ctx, permission) {
		return false, nil
	}

	// @end-chisel-api
	permissions, err := u.TeamPermissions(ctx, team)
	if err != nil {
		return false, err
	}

	return slices.Contains(permissions, permission) ||
		slices.Contains(permissions, "*") ||
		strings.HasSuffix(permission, ":create") && slices.Contains(permissions, "*:create") ||
		strings.HasSuffix(permission, ":update") && slices.Contains(permissions, "*:update"), nil
}

// @end-chisel-teams
