package teaminvitations

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
)

// Accept adds the invited user to the team. The link in the invitation email
// is signed, so only its recipient may use it.
func Accept(r *web.Request) *web.Response {
	invitation, err := model.Query[models.TeamInvitation]().With("team").FromRoute(r, "invitation")
	if err != nil {
		return web.Fail(err)
	}

	member, err := model.Query[models.User]().WhereEq("email", invitation.Email).First(r)
	if db.IsNotFound(err) {
		return web.Invalid("email", "We were unable to find a registered user with this email address.")
	}
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		onTeam, err := invitation.Team.HasUserWithEmail(ctx, invitation.Email)
		if err != nil {
			return err
		}

		if !onTeam {
			role := ""
			if invitation.Role != nil {
				role = *invitation.Role
			}

			if err := actions.AddTeamMember(ctx, invitation.Team, &member, role); err != nil {
				return err
			}
		}

		return model.Delete(ctx, &invitation)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard").With("flash", map[string]string{
		"banner":      "Great! You have accepted the invitation to join the " + invitation.Team.Name + " team.",
		"bannerStyle": "success",
	})
}

func Destroy(r *web.Request) *web.Response {
	invitation, err := model.Query[models.TeamInvitation]().With("team").FromRoute(r, "invitation")
	if err != nil {
		return web.Fail(err)
	}

	if allowed, err := auth.Can(r, policies.RemoveTeamMember(invitation.Team)); err != nil {
		return web.Fail(err)
	} else if !allowed {
		return web.Abort(http.StatusForbidden)
	}

	if err := model.Delete(r, &invitation); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
