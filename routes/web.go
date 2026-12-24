package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/handlers/currentteam"
	"app/handlers/currentuser"
	"app/handlers/otherbrowsersessions"
	"app/handlers/passwordconfirmations"
	"app/handlers/passwordresetlinks"
	"app/handlers/passwordresets"
	"app/handlers/passwords"
	"app/handlers/privacypolicy"
	"app/handlers/profile"
	"app/handlers/profileinformation"
	"app/handlers/profilephotos"
	"app/handlers/recoverycodes"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/teaminvitations"
	"app/handlers/teammembers"
	"app/handlers/teams"
	"app/handlers/termsofservice"
	"app/handlers/twofactor"
	"app/handlers/twofactorchallenges"
	"app/handlers/twofactorconfirmations"
	"app/handlers/twofactorqrcodes"
	"app/handlers/twofactorsecretkeys"
	"app/handlers/verification"
	"app/handlers/welcome"
	"app/support/features"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	// @chisel-terms
	if features.TermsAndPrivacyPolicy {
		route.Get("/terms-of-service", termsofservice.Show).Name("terms.show")
		route.Get("/privacy-policy", privacypolicy.Show).Name("policy.show")
	}

	// @end-chisel-terms
	guestRoutes(route)
	authRoutes(route)
	profileRoutes(route)
	// @chisel-2fa
	twoFactorRoutes(route)
	// @end-chisel-2fa
	// @chisel-api
	apiTokenRoutes(route)
	// @end-chisel-api
	// @chisel-teams
	teamRoutes(route)
	// @end-chisel-teams

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

func guestRoutes(route *routing.Router) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Name("login.store")

		// @chisel-registration
		if features.Registration {
			route.Get("/register", registrations.Create).Name("register")
			route.Post("/register", registrations.Store).Name("register.store")
		}

		// @end-chisel-registration
		route.Get("/forgot-password", passwordresetlinks.Create).Name("password.request")
		route.Post("/forgot-password", passwordresetlinks.Store).Name("password.email")
		route.Get("/reset-password/{token}", passwordresets.Create).Name("password.reset")
		route.Post("/reset-password", passwordresets.Store).Name("password.update")

		// @chisel-2fa
		route.Get("/two-factor-challenge", twofactorchallenges.Create).Name("two-factor.login")
		route.Post("/two-factor-challenge", twofactorchallenges.Store).Name("two-factor.login.store")
		// @end-chisel-2fa
	})
}

func authRoutes(route *routing.Router) {
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		// @chisel-email-verification
		route.Get("/email/verify", verification.Notice).Name("verification.notice")
		route.Post("/email/verification-notification", verification.Store).Name("verification.send").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		route.Get("/email/verify/{id}/{hash}", verification.Verify).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))

		// @end-chisel-email-verification
		route.Get("/user/confirm-password", passwordconfirmations.Show).Name("password.confirm")
		route.Post("/user/confirm-password", passwordconfirmations.Store).Name("password.confirm.store")
		route.Get("/user/confirmed-password-status", passwordconfirmations.Status).Name("password.confirmation")

		verified(route).Inertia("/dashboard", "Dashboard").Name("dashboard")
	})
}

func profileRoutes(route *routing.Router) {
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/user/profile", profile.Show).Name("profile.show")
		route.Put("/user/profile-information", profileinformation.Update).Name("user-profile-information.update")
		route.Put("/user/password", passwords.Update).Name("user-password.update")
		route.Delete("/user/other-browser-sessions", otherbrowsersessions.Destroy).Name("other-browser-sessions.destroy")
		// @chisel-profile-photos
		route.Delete("/user/profile-photo", profilephotos.Destroy).Name("current-user-photo.destroy")
		// @end-chisel-profile-photos

		// @chisel-account-deletion
		if features.AccountDeletion {
			route.Delete("/user", currentuser.Destroy).Name("current-user.destroy")
		}

		// @end-chisel-account-deletion
	})
}

// @chisel-2fa
func twoFactorRoutes(route *routing.Router) {
	if !features.TwoFactorAuthentication {
		return
	}

	confirmed := route.Middleware(auth.Authenticate{}, passwordconfirmations.Required{})

	confirmed.Post("/user/two-factor-authentication", twofactor.Store).Name("two-factor.enable")
	confirmed.Delete("/user/two-factor-authentication", twofactor.Destroy).Name("two-factor.disable")
	confirmed.Post("/user/confirmed-two-factor-authentication", twofactorconfirmations.Store).Name("two-factor.confirm")
	confirmed.Get("/user/two-factor-qr-code", twofactorqrcodes.Show).Name("two-factor.qr-code")
	confirmed.Get("/user/two-factor-secret-key", twofactorsecretkeys.Show).Name("two-factor.secret-key")
	confirmed.Get("/user/two-factor-recovery-codes", recoverycodes.Index).Name("two-factor.recovery-codes")
	confirmed.Post("/user/two-factor-recovery-codes", recoverycodes.Store).Name("two-factor.regenerate-recovery-codes")
}

// @end-chisel-2fa
// @chisel-api
func apiTokenRoutes(route *routing.Router) {
	if !features.API {
		return
	}

	tokens := verified(route.Middleware(auth.Authenticate{}))

	tokens.Get("/user/api-tokens", apitokens.Index).Name("api-tokens.index")
	tokens.Post("/user/api-tokens", apitokens.Store).Name("api-tokens.store")
	tokens.Put("/user/api-tokens/{token}", apitokens.Update).Name("api-tokens.update")
	tokens.Delete("/user/api-tokens/{token}", apitokens.Destroy).Name("api-tokens.destroy")
}

// @end-chisel-api
// @chisel-teams
func teamRoutes(route *routing.Router) {
	if !features.Teams {
		return
	}

	group := verified(route.Middleware(auth.Authenticate{}))

	group.Get("/teams/create", teams.Create).Name("teams.create")
	group.Post("/teams", teams.Store).Name("teams.store")
	group.Get("/teams/{team}", teams.Show).Name("teams.show")
	group.Put("/teams/{team}", teams.Update).Name("teams.update")
	group.Delete("/teams/{team}", teams.Destroy).Name("teams.destroy")
	group.Put("/current-team", currentteam.Update).Name("current-team.update")
	group.Post("/teams/{team}/members", teammembers.Store).Name("team-members.store")
	group.Put("/teams/{team}/members/{user}", teammembers.Update).Name("team-members.update")
	group.Delete("/teams/{team}/members/{user}", teammembers.Destroy).Name("team-members.destroy")
	group.Get("/team-invitations/{invitation}", teaminvitations.Accept).Name("team-invitations.accept").
		Middleware(middleware.ValidateSignature{})
	group.Delete("/team-invitations/{invitation}", teaminvitations.Destroy).Name("team-invitations.destroy")
}

// @end-chisel-teams

// verified requires a verified email address on the routes when email
// verification is on.
func verified(route *routing.Router) *routing.Router {
	// @chisel-email-verification
	if features.EmailVerification {
		return route.Middleware(auth.RequireVerifiedEmail{})
	}

	// @end-chisel-email-verification
	return route
}
