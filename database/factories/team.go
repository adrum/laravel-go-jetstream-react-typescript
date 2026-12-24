package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Team makes a team that isn't anyone's personal team, with an owner of its
// own.
var Team = factory.New(func(fake *factory.Faker) models.Team {
	return models.Team{Name: fake.Unique().Company()}
}).For(User, "owner")
