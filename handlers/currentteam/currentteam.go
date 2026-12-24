package currentteam

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type SwitchTeam struct {
	TeamID int64 `json:"team_id"`
}

func Update(r *web.Request) *web.Response {
	form, err := r.Bind[SwitchTeam]()
	if err != nil {
		return web.Fail(err)
	}

	team, err := model.Find[models.Team](r, form.TeamID)
	if err != nil {
		return web.Fail(err)
	}

	switched, err := r.User[models.User]().SwitchTeam(r, &team)
	if err != nil {
		return web.Fail(err)
	}
	if !switched {
		return web.Abort(http.StatusForbidden)
	}

	return web.RedirectRoute("dashboard").WithStatus(http.StatusSeeOther)
}
