package teammembers

import (
	"net/http"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/mails"
	"app/models"
	"app/policies"
	"app/support/features"
)

type AddTeamMember struct {
	Email string `json:"email" transform:"lowercase"`
	Role  string `json:"role"`
}

func (f *AddTeamMember) Rules(r *web.Request) (validation.Rules, error) {
	email := []validation.Rule{rule.Required, rule.Email}
	if features.TeamInvitations {
		email = append(email, rule.Unique("team_invitations", "email").
			Where("team_id", r.PathValue("team")).
			Message("This user has already been invited to the team."))
	} else {
		email = append(email, rule.Exists("users", "email").
			Message("We were unable to find a registered user with this email address."))
	}

	return validation.For(f,
		rule.Field(&f.Email, email...),
		rule.Field(&f.Role, rule.Required, validRole()),
	), nil
}

type UpdateRole struct {
	Role string `json:"role"`
}

func (f *UpdateRole) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Role, rule.Required, validRole()))
}

func Store(r *web.Request) *web.Response {
	team, err := model.FromRoute[models.Team](r, "team")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.AddTeamMember(&team)); err != nil {
		return web.Fail(err)
	}

	form, err := r.ValidateIn[AddTeamMember]("addTeamMember")
	if err != nil {
		return web.Fail(err)
	}

	onTeam, err := team.HasUserWithEmail(r, form.Email)
	if err != nil {
		return web.Fail(err)
	}
	if onTeam {
		return invalid("addTeamMember", "email", "This user already belongs to the team.")
	}

	if features.TeamInvitations {
		err = invite(r, &team, &form)
	} else {
		err = add(r, &team, &form)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	team, err := model.FromRoute[models.Team](r, "team")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateTeamMember(&team)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateRole]()
	if err != nil {
		return web.Fail(err)
	}

	member, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.UpdateJoinRow(r, &team, member, db.Values{"role": form.Role}, "users"); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	team, err := model.FromRoute[models.Team](r, "team")
	if err != nil {
		return web.Fail(err)
	}

	member, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	if allowed, err := auth.Can(r, policies.RemoveTeamMember(&team)); err != nil {
		return web.Fail(err)
	} else if !allowed && user.ID != member.ID {
		return web.Abort(http.StatusForbidden)
	}

	if member.OwnsTeam(&team) {
		return invalid("removeTeamMember", "team", "You may not leave a team that you created.")
	}

	if err := team.RemoveUser(r, &member); err != nil {
		return web.Fail(err)
	}

	if user.ID == member.ID {
		return web.RedirectRoute("dashboard")
	}

	return web.Back()
}

func add(r *web.Request, team *models.Team, form *AddTeamMember) error {
	member, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if err != nil {
		return err
	}

	return actions.AddTeamMember(r, team, &member, form.Role)
}

func invite(r *web.Request, team *models.Team, form *AddTeamMember) error {
	invitation := models.TeamInvitation{TeamID: team.ID, Email: form.Email, Role: &form.Role}
	if err := model.Create(r, &invitation); err != nil {
		return err
	}

	accept, err := urls.SignedRoute(r, "team-invitations.accept", "invitation", invitation.ID)
	if err != nil {
		return err
	}

	message := mails.TeamInvitation{Invitation: invitation, Team: *team, AcceptURL: accept}
	// @chisel-registration
	if features.Registration {
		if message.RegisterURL, err = urls.Route(r, "register"); err != nil {
			return err
		}
	}

	// @end-chisel-registration
	return mail.To(mail.Addr(form.Email)).Send(r, message)
}

func validRole() validation.Rule {
	keys := make([]string, 0, len(models.Roles))
	for _, role := range models.Roles {
		keys = append(keys, role.Key)
	}

	return rule.Message(rule.In(slices.Clip(keys)...), "The :attribute must be a valid role.")
}

func invalid(bag, field, message string) *web.Response {
	return web.Fail(&web.InputError{
		Fields: validation.Errors{{Field: field, Messages: []string{message}}},
		Bag:    bag,
	})
}
