package bootstrap

import (
	"context"

	passkeys "github.com/WendellAdriel/laravel-go-passkeys"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/policies"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support/features"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Replace(middleware.EncryptCookies{Except: []string{"appearance"}})

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})

			m.Web.Append(web.MiddlewareFunc(shareAppearance))
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Packages: []laravel.Package{
			// @chisel-passkeys
			passkeys.New(func(cfg *passkeys.Config[models.User]) {
				cfg.Routes = features.Passkeys
				cfg.Redirect = "/dashboard"

				// Without an APP_KEY, the package refuses to start, which would
				// stop key:generate from making one. The application can't
				// serve requests without an APP_KEY anyway.
				if cfg.UserHandleSecret == "" {
					cfg.UserHandleSecret = "missing-app-key"
				}
			}),
			// @end-chisel-passkeys
		},

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
		"jetstream": inertia.Lazy(func(ctx context.Context) (map[string]any, error) {
			return jetstream(r)
		}),
		"auth.user": inertia.Lazy(func(ctx context.Context) (*sharedUser, error) {
			return currentUser(r)
		}),
	}, nil
}

// jetstream tells the frontend which features are on, as Jetstream's
// ShareInertiaData middleware does.
func jetstream(r *web.Request) (map[string]any, error) {
	props := map[string]any{
		"canUpdatePassword":           features.UpdatePasswords,
		"canUpdateProfileInformation": features.UpdateProfileInformation,
		"flash":                       r.Session().Get("flash"),
		// @chisel-2fa
		"canManageTwoFactorAuthentication": features.TwoFactorAuthentication,
		// @end-chisel-2fa
		// @chisel-email-verification
		"hasEmailVerification": features.EmailVerification,
		// @end-chisel-email-verification
		// @chisel-account-deletion
		"hasAccountDeletionFeatures": features.AccountDeletion,
		// @end-chisel-account-deletion
		// @chisel-api
		"hasApiFeatures": features.API,
		// @end-chisel-api
		// @chisel-teams
		"hasTeamFeatures": features.Teams,
		"canCreateTeams":  false,
		// @end-chisel-teams
		// @chisel-terms
		"hasTermsAndPrivacyPolicyFeature": features.TermsAndPrivacyPolicy,
		// @end-chisel-terms
		"managesProfilePhotos": false,
	}

	// @chisel-profile-photos
	props["managesProfilePhotos"] = features.ProfilePhotos

	// @end-chisel-profile-photos
	// @chisel-teams
	if user := models.CurrentUser(r); user != nil && features.Teams {
		allowed, err := auth.Can(r, policies.CreateTeam())
		if err != nil {
			return nil, err
		}

		props["canCreateTeams"] = allowed
	}

	// @end-chisel-teams
	return props, nil
}

// sharedUser is the logged-in user as every page receives it: the user's
// own fields, along with the extras that the layout and profile page read.
type sharedUser struct {
	*models.User
	// @chisel-teams
	AllTeams []models.Team
	// @end-chisel-teams
	// @chisel-2fa
	TwoFactorEnabled bool
	// @end-chisel-2fa
}

func (u sharedUser) MarshalJSON() ([]byte, error) {
	extras := map[string]any{
		// @chisel-teams
		"all_teams": u.AllTeams,
		// @end-chisel-teams
		// @chisel-2fa
		"two_factor_enabled": u.TwoFactorEnabled,
		// @end-chisel-2fa
	}

	return models.MergeJSON(u.User, extras)
}

func currentUser(r *web.Request) (*sharedUser, error) {
	user := models.CurrentUser(r)
	if user == nil {
		return nil, nil
	}

	shared := &sharedUser{User: user}

	// @chisel-2fa
	shared.TwoFactorEnabled = features.TwoFactorAuthentication && user.TwoFactorSecret != nil

	// @end-chisel-2fa
	// @chisel-teams
	if features.Teams {
		if _, err := user.LoadCurrentTeam(r); err != nil {
			return nil, err
		}

		teams, err := user.AllTeams(r)
		if err != nil {
			return nil, err
		}

		shared.AllTeams = teams
	}

	// @end-chisel-teams
	return shared, nil
}

func shareAppearance(r *web.Request, next web.Next) *web.Response {
	inertia.ViewData(r, "appearance", cookieOr(r, "appearance", "system"))

	return next(r)
}

func cookieOr(r *web.Request, name, fallback string) string {
	if c, err := r.Cookie(name); err == nil && c.Value != "" {
		return c.Value
	}

	return fallback
}
