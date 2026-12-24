package teams

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
)

type TeamName struct {
	Name string `json:"name"`
}

func (f *TeamName) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(255)))
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateTeam()); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Teams/Create")
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateTeam()); err != nil {
		return web.Fail(err)
	}

	form, err := r.ValidateIn[TeamName]("createTeam")
	if err != nil {
		return web.Fail(err)
	}

	if _, err := actions.CreateTeam(r, r.User[models.User](), form.Name); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}

func Show(r *web.Request) *web.Response {
	team, err := model.Query[models.Team]().
		With("owner", "users", "team_invitations").
		FromRoute(r, "team")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewTeam(&team)); err != nil {
		return web.Fail(err)
	}

	can := func(ability auth.Ability[models.User]) bool {
		allowed, _ := auth.Can(r, ability)

		return allowed
	}

	return inertia.Render("Teams/Show", inertia.Props{
		"team":                 team,
		"availableRoles":       models.Roles,
		"availablePermissions": models.Permissions(),
		// @chisel-api
		"defaultPermissions": models.DefaultTokenPermissions,
		// @end-chisel-api
		"permissions": map[string]bool{
			"canAddTeamMembers":    can(policies.AddTeamMember(&team)),
			"canDeleteTeam":        can(policies.DeleteTeam(&team)),
			"canRemoveTeamMembers": can(policies.RemoveTeamMember(&team)),
			"canUpdateTeam":        can(policies.UpdateTeam(&team)),
			"canUpdateTeamMembers": can(policies.UpdateTeamMember(&team)),
		},
	})
}

func Update(r *web.Request) *web.Response {
	team, err := model.FromRoute[models.Team](r, "team")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateTeam(&team)); err != nil {
		return web.Fail(err)
	}

	form, err := r.ValidateIn[TeamName]("updateTeamName")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &team, db.Values{"name": form.Name}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	team, err := model.FromRoute[models.Team](r, "team")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.DeleteTeam(&team)); err != nil {
		return web.Fail(err)
	}

	if team.PersonalTeam {
		return web.Fail(&web.InputError{
			Fields: validation.Errors{{Field: "team", Messages: []string{"You may not delete your personal team."}}},
			Bag:    "deleteTeam",
		})
	}

	if err := actions.DeleteTeam(r, &team); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}
