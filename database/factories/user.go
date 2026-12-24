package factories

import (
	"context"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/factory"

	"app/actions"
	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
	}
})

// @chisel-teams
// UserWithPersonalTeam makes a user who owns a personal team, which is their
// current team.
var UserWithPersonalTeam = User.AfterCreating(func(ctx context.Context, user *models.User) error {
	_, err := actions.CreatePersonalTeam(ctx, user)

	return err
})

// @end-chisel-teams

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}

// @chisel-2fa
// TwoFactorSecret is the secret of users made with the WithTwoFactor state.
const TwoFactorSecret = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"

func WithTwoFactor(user *models.User) {
	secret := crypt.NewEncrypted(TwoFactorSecret)
	codes := crypt.NewEncrypted([]string{"recovery-code-1", "recovery-code-2"})
	now := time.Now()

	user.TwoFactorSecret = &secret
	user.TwoFactorRecoveryCodes = &codes
	user.TwoFactorConfirmedAt = &now
}

// @end-chisel-2fa
