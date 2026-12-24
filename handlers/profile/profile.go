package profile

import (
	"cmp"
	"time"

	passkeys "github.com/WendellAdriel/laravel-go-passkeys"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/features"
	"app/support/useragent"
)

type browserSession struct {
	Agent           useragent.Agent `json:"agent"`
	IPAddress       *string         `json:"ip_address"`
	IsCurrentDevice bool            `json:"is_current_device"`
	LastActive      string          `json:"last_active"`
}

// @chisel-passkeys
type passkey struct {
	ID                     int64   `json:"id"`
	Name                   string  `json:"name"`
	Authenticator          *string `json:"authenticator"`
	AuthenticatorIconLight string  `json:"authenticator_icon_light,omitempty"`
	AuthenticatorIconDark  string  `json:"authenticator_icon_dark,omitempty"`
	CreatedAtDiff          *string `json:"created_at_diff"`
	LastUsedAtDiff         *string `json:"last_used_at_diff"`
}

// @end-chisel-passkeys

func Show(r *web.Request) *web.Response {
	user := r.User[models.User]()

	// @chisel-2fa
	if err := validateTwoFactorState(r, user); err != nil {
		return web.Fail(err)
	}

	// @end-chisel-2fa
	sessions, err := browserSessions(r, user)
	if err != nil {
		return web.Fail(err)
	}

	// @chisel-passkeys
	keys, err := userPasskeys(r, user)
	if err != nil {
		return web.Fail(err)
	}

	// @end-chisel-passkeys
	return inertia.Render("Profile/Show", inertia.Props{
		// @chisel-2fa
		"confirmsTwoFactorAuthentication": features.ConfirmTwoFactorAuthentication,
		// @end-chisel-2fa
		"sessions": sessions,
		// @chisel-passkeys
		"canManagePasskeys": features.Passkeys,
		"passkeys":          keys,
		// @end-chisel-passkeys
	})
}

func browserSessions(r *web.Request, user *models.User) ([]browserSession, error) {
	cfg := config.From(r).Session
	if cfg.Driver != "database" {
		return []browserSession{}, nil
	}

	ctx := r.Context()
	if cfg.Connection != "" {
		ctx = db.Connection(ctx, cfg.Connection)
	}

	type row struct {
		ID           string    `db:"id"`
		IPAddress    *string   `db:"ip_address"`
		UserAgent    *string   `db:"user_agent"`
		LastActivity time.Time `db:"last_activity"`
	}

	rows, err := db.Table(cmp.Or(cfg.Table, "sessions")).
		Select("id", "ip_address", "user_agent", "last_activity").
		WhereEq("user_id", user.ID).
		OrderByDesc("last_activity").
		Get[row](ctx)
	if err != nil {
		return nil, err
	}

	sessions := make([]browserSession, 0, len(rows))
	for _, s := range rows {
		agent := ""
		if s.UserAgent != nil {
			agent = *s.UserAgent
		}

		sessions = append(sessions, browserSession{
			Agent:           useragent.Parse(agent),
			IPAddress:       s.IPAddress,
			IsCurrentDevice: s.ID == r.Session().ID(),
			LastActive:      date.ForHumans(r, s.LastActivity),
		})
	}

	return sessions, nil
}

// @chisel-passkeys
func userPasskeys(r *web.Request, user *models.User) ([]passkey, error) {
	if !features.Passkeys {
		return []passkey{}, nil
	}

	list, err := model.Query[passkeys.Passkey]().WhereEq("user_id", user.ID).Latest("created_at").Get(r)
	if err != nil {
		return nil, err
	}

	keys := make([]passkey, 0, len(list))
	for _, key := range list {
		item := passkey{ID: key.ID, Name: key.Name, CreatedAtDiff: new(date.ForHumans(r, key.CreatedAt))}
		if name := key.Authenticator(); name != "" {
			item.Authenticator = &name
			item.AuthenticatorIconLight = key.AuthenticatorIcon("light")
			item.AuthenticatorIconDark = key.AuthenticatorIcon("dark")
		}
		if key.LastUsedAt != nil {
			item.LastUsedAtDiff = new(date.ForHumans(r, *key.LastUsedAt))
		}

		keys = append(keys, item)
	}

	return keys, nil
}

// @end-chisel-passkeys
// @chisel-2fa
// validateTwoFactorState turns two-factor authentication back off when the
// user started enabling it but reloaded the page without confirming it.
func validateTwoFactorState(r *web.Request, user *models.User) error {
	if !features.ConfirmTwoFactorAuthentication {
		return nil
	}

	now := date.Now(r).Unix()
	session := r.Session()

	if user.TwoFactorSecret == nil && user.TwoFactorConfirmedAt == nil {
		session.Put("two_factor_empty_at", now)
	}

	if _, confirming := session.Value[int64]("two_factor_confirming_at"); user.TwoFactorSecret != nil &&
		user.TwoFactorConfirmedAt == nil && session.Has("two_factor_empty_at") && !confirming {
		session.Put("two_factor_confirming_at", now)
	}

	_, codeSubmitted := session.OldInput("code")
	confirmingAt, _ := session.Value[int64]("two_factor_confirming_at")
	if user.TwoFactorSecret != nil && user.TwoFactorConfirmedAt == nil && !codeSubmitted && confirmingAt != now {
		err := model.Update(r, user, db.Values{
			"two_factor_secret":         nil,
			"two_factor_recovery_codes": nil,
			"two_factor_confirmed_at":   nil,
		})
		if err != nil {
			return err
		}

		session.Put("two_factor_empty_at", now)
		session.Forget("two_factor_confirming_at")
	}

	return nil
}

// @end-chisel-2fa
