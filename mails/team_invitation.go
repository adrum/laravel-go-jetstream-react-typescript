package mails

import (
	"context"

	"go.laravel.com/mail"

	"app/models"
)

// TeamInvitation invites someone to join a team.
type TeamInvitation struct {
	Invitation  models.TeamInvitation
	Team        models.Team
	AcceptURL   string
	RegisterURL string
}

func (m TeamInvitation) Build(context.Context) mail.Message {
	return mail.Message{
		Subject: "Team Invitation",
		View:    "mails.team-invitation",
		Data:    m,
	}
}
