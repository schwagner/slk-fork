//go:build goolm && sqlite_fts5

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/rs/zerolog"
	"maunium.net/go/mautrix/id"

	"github.com/gammons/slk/internal/config"
)

// matrixAddAccount is slk --add-matrix [name]: it logs a new Matrix
// account in, verifies the device, and adds the account to [matrix]
// accounts, so the next start connects it beside the others. Nothing is
// written to the config unless login and verification succeed.
func matrixAddAccount(args []string) error {
	if len(args) > 1 {
		return errors.New("usage: slk --add-matrix [name]")
	}
	configPath := filepath.Join(xdgConfig(), "config.toml")
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}
	logger, err := openMatrixLog(true)
	if err != nil {
		return err
	}
	ctx := context.Background()
	p := newMatrixPrompter()
	root := matrixDataDir()
	names := slices.Clone(cfg.Matrix.Accounts)

	// An unnamed account (slk --matrix with no [matrix] accounts) needs
	// a name first: once accounts are named, the first name's directory
	// is where it lives.
	nameExisting := len(names) == 0 && fileExists(filepath.Join(root, matrixDBFiles[0]))
	if nameExisting {
		user, err := storedMatrixUser(ctx, matrixAccount{dir: root}, logger)
		if err != nil {
			return fmt.Errorf("reading the existing Matrix account: %w", err)
		}
		if user != "" {
			fmt.Printf("Your existing Matrix account (%s) needs a name too, now that there will be more than one.\n", user)
			name, err := askMatrixAccountName(p, "Name for it", matrixAccountNameFor(user), names)
			if err != nil {
				return err
			}
			names = append(names, name)
		} else {
			nameExisting = false // no session in it: nothing to keep
		}
	}

	var name string
	if len(args) == 1 {
		name = args[0]
		if err := checkMatrixAccountName(name, names); err != nil {
			return err
		}
	} else if name, err = askMatrixAccountName(p, "Name for the new account (e.g. work)", "", names); err != nil {
		return err
	}
	dir := filepath.Join(root, name)
	if fileExists(filepath.Join(dir, matrixDBFiles[0])) {
		return fmt.Errorf("%s already holds a Matrix account; add %q to [matrix] accounts in %s, or remove that directory", dir, name, configPath)
	}

	// Log in inside a staging directory that becomes the account's only
	// once it is ready: an add stopped at a prompt (Ctrl-C) leaves no
	// account behind, and the next add of the name clears what it left.
	// Account names never start with a dot, so this is no account's.
	staging := matrixAccount{name: name, dir: filepath.Join(root, ".adding-"+name)}
	removeMatrixAccountFiles(staging.dir)
	user, err := loginNewMatrixAccount(ctx, staging, p, logger)
	if err != nil {
		removeMatrixAccountFiles(staging.dir)
		return err
	}
	if err := os.Rename(staging.dir, dir); err != nil {
		return fmt.Errorf("moving the new account into %s: %w (it is logged in, in %s)", dir, err, staging.dir)
	}

	names = append(names, name)
	if err := setMatrixAccounts(configPath, names); err != nil {
		return fmt.Errorf("%w; the account is logged in, in %s", err, dir)
	}
	if nameExisting {
		// Move it now, so the directories match the config at once; the
		// next start would move it otherwise.
		if _, err := adoptUnnamedMatrixAccount(root, filepath.Join(root, names[0])); err != nil {
			fmt.Printf("Could not move the existing account into %s yet (%v); slk moves it on its next start.\n", filepath.Join(root, names[0]), err)
		}
	}
	fmt.Printf("\nAdded %s as Matrix account %q. [matrix] accounts is now %s.\n", user, name, strings.Join(names, ", "))
	fmt.Println("It connects the next time slk starts (slk --matrix, or slk with Slack workspaces).")
	return nil
}

// loginNewMatrixAccount logs in and verifies a new account in a.dir,
// and returns its user. On failure it logs out a session it opened, so
// the homeserver keeps no device for an account slk dropped.
func loginNewMatrixAccount(ctx context.Context, a matrixAccount, p *matrixPrompter, logger zerolog.Logger) (user id.UserID, err error) {
	b, err := openMatrixBackend(a, logger)
	if err != nil {
		return "", err
	}
	defer func() {
		if err != nil && b.UserID() != "" {
			_ = b.Logout(ctx)
		}
		b.Stop()
	}()
	if _, err := b.Load(ctx); err != nil {
		return "", fmt.Errorf("opening %s: %w", a.label(), err)
	}
	password, err := matrixLogin(ctx, b, p)
	if err != nil {
		return "", err
	}
	if err := matrixVerify(ctx, b, p, password); err != nil {
		return "", err
	}
	return b.UserID(), nil
}

// storedMatrixUser is the user a's database holds a session for.
func storedMatrixUser(ctx context.Context, a matrixAccount, logger zerolog.Logger) (id.UserID, error) {
	b, err := openMatrixBackend(a, logger)
	if err != nil {
		return "", err
	}
	defer b.Stop()
	return b.StoredUserID(ctx)
}

// askMatrixAccountName prompts until it gets a usable name not in taken.
func askMatrixAccountName(p *matrixPrompter, prompt, def string, taken []string) (string, error) {
	for {
		name, err := p.line(prompt, def)
		if err != nil {
			return "", err
		}
		if err := checkMatrixAccountName(name, taken); err != nil {
			fmt.Println(err)
			continue
		}
		return name, nil
	}
}

// checkMatrixAccountName refuses a name that cannot be a directory or is
// already taken.
func checkMatrixAccountName(name string, taken []string) error {
	if err := config.ValidMatrixAccountName(name); err != nil {
		return err
	}
	if slices.Contains(taken, name) {
		return fmt.Errorf("there is already a Matrix account named %q", name)
	}
	return nil
}

// matrixAccountNameFor suggests an account name for user: its localpart,
// made a usable directory name, or "" when nothing is left of it.
func matrixAccountNameFor(user id.UserID) string {
	local, _, err := user.Parse()
	if err != nil {
		return ""
	}
	name := strings.TrimLeft(strings.NewReplacer("/", "-", `\`, "-").Replace(local), ".")
	if config.ValidMatrixAccountName(name) != nil {
		return ""
	}
	return name
}
