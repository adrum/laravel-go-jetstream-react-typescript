package commands

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"golang.org/x/tools/imports"
)

// InstallFeatures asks which of the starter kit's optional features to keep,
// removes the code, routes, migrations, and tests of the others, and then
// removes itself.
type InstallFeatures struct {
	answers string
	noNode  bool
}

func (*InstallFeatures) Name() string        { return "install:features" }
func (*InstallFeatures) Description() string { return "Choose which starter kit features to keep" }

func (cmd *InstallFeatures) Flags(flags *flag.FlagSet) {
	flags.StringVar(&cmd.answers, "answers", "", "A JSON object of answers that skips the prompts, such as "+
		`{"auth_features":["registration"],"jetstream_features":["teams"]}`)
	flags.BoolVar(&cmd.noNode, "no-node", false, "Skip installing npm packages and building assets")
}

// Features are the features that install:features keeps.
type Features struct {
	Auth      []string `json:"auth_features"`
	Jetstream []string `json:"jetstream_features"`
}

var (
	authFeatures = []console.Item[string]{
		{Value: "registration", Label: "Registration"},
		{Value: "email-verification", Label: "Email verification"},
		{Value: "2fa", Label: "Two-factor authentication"},
		{Value: "passkeys", Label: "Passkeys"},
		{Value: "terms", Label: "Terms of service & privacy policy"},
	}
	jetstreamFeatures = []console.Item[string]{
		{Value: "teams", Label: "Teams"},
		{Value: "api", Label: "API tokens"},
		{Value: "profile-photos", Label: "Profile photos"},
		{Value: "account-deletion", Label: "Account deletion"},
	}
)

func (cmd *InstallFeatures) Run(ctx context.Context, c *console.Console) error {
	root := config.From(ctx).App.BasePath

	selected, err := cmd.ask(ctx, c)
	if err != nil {
		return err
	}

	if err := Chisel(root, selected); err != nil {
		return err
	}

	if _, err := c.Spin("Tidying Go modules...", func() (struct{}, error) {
		return struct{}{}, run(root, "go", "mod", "tidy")
	}); err != nil {
		return err
	}

	if !cmd.noNode {
		for _, step := range [][]string{{"npm", "install"}, {"npm", "run", "check:fix"}, {"npm", "run", "build"}} {
			if _, err := c.Spin("Running "+strings.Join(step, " ")+"...", func() (struct{}, error) {
				return struct{}{}, run(root, step[0], step[1:]...)
			}); err != nil {
				return err
			}
		}
	}

	c.Success("Removed the features you didn't keep.")

	return nil
}

func (cmd *InstallFeatures) ask(ctx context.Context, c *console.Console) (Features, error) {
	if cmd.answers != "" {
		var answers Features
		if err := json.Unmarshal([]byte(cmd.answers), &answers); err != nil {
			return Features{}, fmt.Errorf("the --answers aren't valid JSON: %w", err)
		}

		return answers, nil
	}

	auth, err := c.MultiSelect(ctx, "Which authentication features would you like to enable?", authFeatures,
		console.Defaults("registration", "email-verification", "2fa", "passkeys"))
	if err != nil {
		return Features{}, err
	}

	jetstream, err := c.MultiSelect(ctx, "Which Jetstream features would you like to enable?", jetstreamFeatures,
		console.Defaults("teams", "api", "account-deletion"))
	if err != nil {
		return Features{}, err
	}

	return Features{Auth: auth, Jetstream: jetstream}, nil
}

// featureFiles are the files and directories that belong to one feature and
// are deleted when it isn't kept.
var featureFiles = map[string][]string{
	"teams": {
		"models/team.go",
		"models/team_invitation.go",
		"policies",
		"actions/teams.go",
		"mails",
		"resources/views/mails/team-invitation.html",
		"database/factories/team.go",
		"database/migrations/0001_01_01_000005_create_teams_table.go",
		"database/migrations/0001_01_01_000006_create_team_user_table.go",
		"database/migrations/0001_01_01_000007_create_team_invitations_table.go",
		"handlers/teams",
		"handlers/currentteam",
		"handlers/teammembers",
		"handlers/teaminvitations",
		"resources/js/pages/Teams",
		"resources/js/routes/teams",
		"resources/js/routes/current-team",
		"resources/js/routes/team-members",
		"resources/js/routes/team-invitations",
		"tests/feature/teams_test.go",
		"tests/feature/team_members_test.go",
	},
	"api": {
		"models/personal_access_token.go",
		"database/migrations/0001_01_01_000004_create_personal_access_tokens_table.go",
		"handlers/apitokens",
		"resources/js/pages/API",
		"resources/js/routes/api-tokens",
		"tests/feature/api_tokens_test.go",
	},
	"profile-photos": {
		"actions/profile_photos.go",
		"handlers/profilephotos",
	},
	"account-deletion": {
		"actions/users.go",
		"handlers/currentuser",
		"resources/js/pages/Profile/Partials/DeleteUserForm.tsx",
		"resources/js/routes/current-user",
		"tests/feature/delete_account_test.go",
	},
	"registration": {
		"handlers/registrations",
		"resources/js/pages/Auth/Register.tsx",
		"resources/js/routes/register",
		"tests/feature/registration_test.go",
	},
	"email-verification": {
		"handlers/verification",
		"resources/js/pages/Auth/VerifyEmail.tsx",
		"resources/js/routes/verification",
		"tests/feature/email_verification_test.go",
	},
	"2fa": {
		"support/twofactor",
		"handlers/twofactor",
		"handlers/twofactorchallenges",
		"handlers/twofactorconfirmations",
		"handlers/twofactorqrcodes",
		"handlers/twofactorsecretkeys",
		"handlers/recoverycodes",
		"database/migrations/0001_01_01_000003_add_two_factor_columns_to_users_table.go",
		"resources/js/pages/Auth/TwoFactorChallenge.tsx",
		"resources/js/pages/Profile/Partials/TwoFactorAuthenticationForm.tsx",
		"resources/js/routes/two-factor",
		"tests/feature/two_factor_test.go",
	},
	"passkeys": {
		"resources/js/Components/PasskeyVerify.tsx",
		"resources/js/pages/Profile/Partials/ManagePasskeysForm.tsx",
		"resources/js/routes/passkey",
		"tests/feature/passkeys_test.go",
	},
	"terms": {
		"support/markdown",
		"resources/markdown",
		"handlers/termsofservice",
		"handlers/privacypolicy",
		"resources/js/pages/TermsOfService.tsx",
		"resources/js/pages/PrivacyPolicy.tsx",
		"tests/feature/terms_test.go",
	},
}

// Chisel keeps the selected features in the application at root and removes
// the others. Code that belongs to a feature sits between marker comments,
// such as "// @chisel-teams" and "// @end-chisel-teams" in Go or
// "{/* @chisel-teams */}" in TSX: the markers are removed when the feature
// is kept, and the code between them when it isn't. Features that are kept
// but off by default, such as profile photos, are turned on.
func Chisel(root string, selected Features) error {
	keep := slices.Concat(selected.Auth, selected.Jetstream)

	sources, err := sourceFiles(root)
	if err != nil {
		return err
	}

	edit := func(change func(path, content string) (string, error)) error {
		for _, path := range sources {
			if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
				continue
			}

			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}

			changed, err := change(path, string(content))
			if err != nil {
				return err
			}

			if changed != string(content) {
				if err := os.WriteFile(path, []byte(changed), 0o644); err != nil {
					return err
				}
			}
		}

		return nil
	}

	// Teams go first, so the personal team factory is swapped out of the
	// tests while they still exist.
	order := []string{"teams", "api", "teams-or-api", "profile-photos", "account-deletion",
		"registration", "email-verification", "profile-photos-or-email-verification", "2fa", "passkeys", "terms"}

	for _, feature := range order {
		kept := slices.Contains(keep, feature)
		if feature == "teams-or-api" {
			kept = slices.Contains(keep, "teams") || slices.Contains(keep, "api")
		}
		if feature == "profile-photos-or-email-verification" {
			kept = slices.Contains(keep, "profile-photos") || slices.Contains(keep, "email-verification")
		}

		if !kept && feature == "teams" {
			err := edit(func(_, content string) (string, error) {
				return strings.ReplaceAll(content, "factories.UserWithPersonalTeam", "factories.User"), nil
			})
			if err != nil {
				return err
			}
		}

		if kept {
			if toggle, ok := defaultOff[feature]; ok {
				err := edit(func(_, content string) (string, error) {
					return strings.Replace(content, toggle+" = false", toggle+" = true", 1), nil
				})
				if err != nil {
					return err
				}
			}
		}

		err := edit(func(path, content string) (string, error) {
			return rewriteSection(path, content, feature, kept)
		})
		if err != nil {
			return err
		}

		if !kept {
			files := featureFiles[feature]
			if feature == "teams-or-api" {
				files = []string{"models/role.go"}
			}

			for _, file := range files {
				if err := os.RemoveAll(filepath.Join(root, file)); err != nil {
					return err
				}
			}
		}
	}

	if !slices.Contains(keep, "passkeys") {
		if err := removeNpmPackage(root, "@laravel/passkeys"); err != nil {
			return err
		}
	}

	if err := removeSelf(root); err != nil {
		return err
	}

	if err := edit(fixImports); err != nil {
		return err
	}

	return pruneEmptyDirectories(root)
}

// defaultOff names the switch in support/features of each feature that is
// kept but off by default, as in Jetstream.
var defaultOff = map[string]string{
	"terms":          "TermsAndPrivacyPolicy",
	"profile-photos": "ProfilePhotos",
}

func sourceFiles(root string) ([]string, error) {
	var files []string

	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() {
			switch entry.Name() {
			case "node_modules", ".git", "public", "storage", "vendor":
				return filepath.SkipDir
			}

			return nil
		}

		switch filepath.Base(path) {
		case "install_features.go", "install_features_test.go":
			return nil
		}

		switch filepath.Ext(path) {
		case ".go", ".ts", ".tsx":
			files = append(files, path)
		}

		return nil
	})

	return files, err
}

func rewriteSection(path, content, feature string, keep bool) (string, error) {
	tag := regexp.QuoteMeta("chisel-" + feature)
	open := `(?://|\{?/\*)[ \t]*@` + tag + `[ \t]*(?:\*/\}?)?`
	end := `(?://|\{?/\*)[ \t]*@end-` + tag + `[ \t]*(?:\*/\}?)?`

	boundary := `(?:[^\w-]|$)`
	opens := regexp.MustCompile(`(?m)`+open+boundary).FindAllStringIndex(content, -1)
	ends := regexp.MustCompile(`(?m)`+end+boundary).FindAllStringIndex(content, -1)
	if len(opens) != len(ends) {
		return "", fmt.Errorf("%s has unbalanced @chisel-%s markers", path, feature)
	}

	if keep {
		content = regexp.MustCompile(`(?m)^[ \t]*`+open+`[ \t]*\r?\n`).ReplaceAllString(content, "")
		content = regexp.MustCompile(`(?m)^[ \t]*`+end+`[ \t]*\r?\n`).ReplaceAllString(content, "")
		content = regexp.MustCompile(`\{?/\*[ \t]*@`+tag+`[ \t]*\*/\}?[ \t]*`).ReplaceAllString(content, "")
		content = regexp.MustCompile(`[ \t]*\{?/\*[ \t]*@end-`+tag+`[ \t]*\*/\}?`).ReplaceAllString(content, "")

		return content, nil
	}

	content = regexp.MustCompile(`(?ms)^[ \t]*`+open+`[ \t]*\r?\n.*?^[ \t]*`+end+`[ \t]*(?:\r?\n|\z)`).ReplaceAllString(content, "")
	content = regexp.MustCompile(`(?s)\{?/\*[ \t]*@`+tag+`[ \t]*\*/\}?.*?\{?/\*[ \t]*@end-`+tag+`[ \t]*\*/\}?[ \t]*`).ReplaceAllString(content, "")

	return content, nil
}

// fixImports removes the imports that removed code used, and formats the
// Go files.
func fixImports(path, content string) (string, error) {
	if filepath.Ext(path) != ".go" {
		return content, nil
	}

	fixed, err := imports.Process(path, []byte(content), &imports.Options{Comments: true, TabIndent: true, TabWidth: 8, FormatOnly: false})
	if err != nil {
		return "", fmt.Errorf("%s: %w", path, err)
	}

	return string(fixed), nil
}

func removeNpmPackage(root, name string) error {
	path := filepath.Join(root, "package.json")

	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	line := regexp.MustCompile(`(?m)^[ \t]*"` + regexp.QuoteMeta(name) + `":[^\n]*\n`)

	return os.WriteFile(path, line.ReplaceAll(content, nil), 0o644)
}

func removeSelf(root string) error {
	for _, file := range []string{"commands/install_features.go", "tests/feature/install_features_test.go"} {
		if err := os.Remove(filepath.Join(root, file)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}

	path := filepath.Join(root, "commands", "commands.go")

	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	changed, err := rewriteSection(path, string(content), "install-features", false)
	if err != nil {
		return err
	}

	return os.WriteFile(path, []byte(changed), 0o644)
}

func pruneEmptyDirectories(root string) error {
	var dirs []string

	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() {
			switch entry.Name() {
			case "node_modules", ".git", "storage":
				return filepath.SkipDir
			}

			dirs = append(dirs, path)
		}

		return nil
	})
	if err != nil {
		return err
	}

	for _, dir := range slices.Backward(dirs) {
		if entries, err := os.ReadDir(dir); err == nil && len(entries) == 0 && dir != root {
			if err := os.Remove(dir); err != nil {
				return err
			}
		}
	}

	return nil
}

func run(dir, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir

	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s %s: %w\n%s", name, strings.Join(args, " "), err, output)
	}

	return nil
}
