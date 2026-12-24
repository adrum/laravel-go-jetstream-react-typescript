// Package features lists the optional authentication and Jetstream features
// the application turns on, as config/fortify.php and config/jetstream.php do
// in a PHP application. Turn a feature off here to hide it.
package features

// Authentication features.
const (
	// @chisel-registration
	Registration = true
	// @end-chisel-registration
	ResetPasswords = true
	// @chisel-email-verification
	EmailVerification = true
	// @end-chisel-email-verification
	UpdateProfileInformation = true
	UpdatePasswords          = true
	// @chisel-2fa
	TwoFactorAuthentication = true
	// ConfirmTwoFactorAuthentication asks users for a code from their
	// authenticator app before two-factor authentication turns on.
	ConfirmTwoFactorAuthentication = true
	// @end-chisel-2fa
	// @chisel-passkeys
	Passkeys = true
	// @end-chisel-passkeys
)

// Jetstream features.
const (
	// @chisel-terms
	TermsAndPrivacyPolicy = false
	// @end-chisel-terms
	// @chisel-profile-photos
	ProfilePhotos = false
	// @end-chisel-profile-photos
	// @chisel-api
	API = true
	// @end-chisel-api
	// @chisel-teams
	Teams = true
	// TeamInvitations emails people an invitation to join a team, instead of
	// adding registered users to the team right away.
	TeamInvitations = true
	// @end-chisel-teams
	// @chisel-account-deletion
	AccountDeletion = true
	// @end-chisel-account-deletion
)
