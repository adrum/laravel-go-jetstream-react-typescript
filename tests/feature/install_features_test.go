package feature_test

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"app/commands"
)

// TestInstallFeaturesLeavesAWorkingApplication removes features from copies
// of the application and checks that each copy still compiles, passes go
// vet, and type checks.
func TestInstallFeaturesLeavesAWorkingApplication(t *testing.T) {
	if testing.Short() {
		t.Skip("Building copies of the application is slow.")
	}

	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}

	selections := map[string]commands.Features{
		"defaults": {
			Auth:      []string{"registration", "email-verification", "2fa", "passkeys"},
			Jetstream: []string{"teams", "api", "account-deletion"},
		},
		"everything": {
			Auth:      []string{"registration", "email-verification", "2fa", "passkeys", "terms"},
			Jetstream: []string{"teams", "api", "profile-photos", "account-deletion"},
		},
		"nothing":        {},
		"api-only":       {Jetstream: []string{"api"}},
		"teams-only":     {Jetstream: []string{"teams"}},
		"auth-only":      {Auth: []string{"registration", "email-verification", "2fa", "passkeys", "terms"}},
		"photos-no-auth": {Jetstream: []string{"profile-photos", "account-deletion"}},
	}

	for name, selected := range selections {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			copyApplication(t, root, dir)

			if err := commands.Chisel(dir, selected); err != nil {
				t.Fatal(err)
			}

			for _, step := range [][]string{{"go", "build", "./..."}, {"go", "vet", "./..."}} {
				runIn(t, dir, step...)
			}

			// Running each copy's own tests needs the database, so it's
			// opt-in: INSTALL_FEATURES_RUN_TESTS=1 go test ./tests/feature -run InstallFeatures
			if os.Getenv("INSTALL_FEATURES_RUN_TESTS") != "" {
				if env, err := os.ReadFile(filepath.Join(root, ".env")); err == nil {
					if err := os.WriteFile(filepath.Join(dir, ".env"), env, 0o600); err != nil {
						t.Fatal(err)
					}
				}

				runIn(t, dir, "go", "test", "./...")
			}

			if _, err := os.Stat(filepath.Join(root, "node_modules")); err == nil {
				if err := os.Symlink(filepath.Join(root, "node_modules"), filepath.Join(dir, "node_modules")); err != nil {
					t.Fatal(err)
				}

				runIn(t, dir, "npx", "tsc", "--noEmit")
			}

			if leftover := markersIn(t, dir); leftover != "" {
				t.Fatalf("%s still has chisel markers", leftover)
			}
		})
	}
}

func copyApplication(t *testing.T, from, to string) {
	t.Helper()

	err := filepath.WalkDir(from, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		rel, _ := filepath.Rel(from, path)
		if entry.IsDir() {
			switch rel {
			case ".git", "node_modules", "public/build", "storage", "bootstrap/ssr":
				return filepath.SkipDir
			}

			return os.MkdirAll(filepath.Join(to, rel), 0o755)
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		return os.WriteFile(filepath.Join(to, rel), content, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func runIn(t *testing.T, dir string, args ...string) {
	t.Helper()

	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = dir
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v\n%s", strings.Join(args, " "), err, output)
	}
}

func markersIn(t *testing.T, dir string) string {
	t.Helper()

	var found string
	_ = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() && entry.Name() == "node_modules" {
			return filepath.SkipDir
		}

		if ext := filepath.Ext(path); ext == ".go" || ext == ".ts" || ext == ".tsx" {
			content, _ := os.ReadFile(path)
			if strings.Contains(string(content), "@chisel-") {
				found = path
			}
		}

		return nil
	})

	return found
}
