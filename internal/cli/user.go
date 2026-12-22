package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ironsquishy/leviathan/internal/config"
	"github.com/ironsquishy/leviathan/internal/service"
	"github.com/ironsquishy/leviathan/internal/store"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// newUserCmd groups account commands: `leviathan user create <name>`.
func newUserCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "user",
		Short: "Manage dashboard accounts",
	}

	cmd.AddCommand(newUserCreateCmd(), newUserRoleCmd(), newUserPassphraseCmd(), newUserReset2FACmd())
	return cmd
}

func newUserCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <username>",
		Short: "Create an account (prompts for the password)",
		Long: "Create an account. The password is read from the terminal without echo,\n" +
			"or from the first line of stdin when piped, e.g. in an install script.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgPath, _ := cmd.Flags().GetString("config")
			cfg, err := config.Load(cfgPath)
			if err != nil {
				return err
			}
			if err := cfg.EnsureDataDir(); err != nil {
				return fmt.Errorf("create data dir: %w", err)
			}

			password, err := readPassword(cmd.InOrStdin(), cmd.ErrOrStderr())
			if err != nil {
				return err
			}

			db, err := store.Open(cmd.Context(), cfg.DBPath())
			if err != nil {
				return err
			}
			defer db.Close()

			role, err := roleFlag(cmd, db)
			if err != nil {
				return err
			}

			u, err := service.NewAuth(db).WithAudit(service.NewAudit(db)).CreateUser(cmd.Context(), args[0], password, role)
			if errors.Is(err, store.ErrUsernameTaken) {
				return fmt.Errorf("user %q already exists", args[0])
			}
			if errors.Is(err, store.ErrAdmiralExists) {
				return errors.New("there is already an Admiral; use `leviathan user role` to hand it over")
			}
			if err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "created user %s (id %d, role %s)\n", u.Username, u.ID, u.Role)
			return nil
		},
	}

	cmd.Flags().String("role", "", "ADMIRAL, CAPTAIN, OPERATOR, CREW or VISITOR (default: ADMIRAL for the first user, VISITOR after)")
	return cmd
}

// roleFlag reads --role. When it's empty, the first account becomes the
// Admiral (owner), so a fresh install is never left without one.
func roleFlag(cmd *cobra.Command, db *store.Store) (service.Role, error) {
	value, _ := cmd.Flags().GetString("role")
	if value != "" {
		role := service.Role(strings.ToUpper(value))
		if !role.Valid() {
			return "", fmt.Errorf("unknown role %q: use ADMIRAL, CAPTAIN, OPERATOR, CREW or VISITOR", value)
		}
		return role, nil
	}

	n, err := db.CountUsers(cmd.Context())
	if err != nil {
		return "", err
	}
	if n == 0 {
		return service.RoleAdmiral, nil
	}
	return service.RoleVisitor, nil
}

// newUserRoleCmd changes a role from the machine itself. It skips the
// dashboard's permission checks on purpose: whoever can run commands on
// the server already owns it. It's also the only way to hand over the
// Admiral role, and the way back in if the owner's password is lost.
func newUserRoleCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "role <username> <ADMIRAL|CAPTAIN|OPERATOR|CREW|VISITOR>",
		Short: "Change an account's role",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			role := service.Role(strings.ToUpper(args[1]))
			if !role.Valid() {
				return fmt.Errorf("unknown role %q: use ADMIRAL, CAPTAIN, OPERATOR, CREW or VISITOR", args[1])
			}

			cfgPath, _ := cmd.Flags().GetString("config")
			cfg, err := config.Load(cfgPath)
			if err != nil {
				return err
			}
			db, err := store.Open(cmd.Context(), cfg.DBPath())
			if err != nil {
				return err
			}
			defer db.Close()

			u, _, err := db.UserCredentials(cmd.Context(), args[0])
			if errors.Is(err, store.ErrNotFound) {
				return fmt.Errorf("no user named %q", args[0])
			}
			if err != nil {
				return err
			}

			switch {
			case role == service.RoleAdmiral:
				// Hand over ownership; the old Admiral becomes a Captain.
				err = db.TransferAdmiral(cmd.Context(), u.ID)
			case service.Role(u.Role) == service.RoleAdmiral:
				return fmt.Errorf("%s is the Admiral; make someone else Admiral first", u.Username)
			default:
				err = db.SetUserRole(cmd.Context(), u.ID, string(role))
			}
			if err != nil {
				return err
			}
			service.NewAudit(db).Record(cmd.Context(), service.Entry{
				Action: service.ActionUserRole, Target: u.Username, Detail: u.Role + " → " + string(role),
			})

			fmt.Fprintf(cmd.OutOrStdout(), "%s is now %s\n", u.Username, role)
			return nil
		},
	}
}

// newUserPassphraseCmd sets a new passphrase from the machine, for anyone,
// the Admiral included. Like `user role`, it skips the dashboard's checks:
// whoever can run commands on the server already owns it.
func newUserPassphraseCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "passphrase <username>",
		Short: "Set a new passphrase for an account (prompts for it)",
		Long: "Set a new passphrase and log the account out everywhere. The way back in\n" +
			"if you forget yours. Reads it like `user create` does.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgPath, _ := cmd.Flags().GetString("config")
			cfg, err := config.Load(cfgPath)
			if err != nil {
				return err
			}
			db, err := store.Open(cmd.Context(), cfg.DBPath())
			if err != nil {
				return err
			}
			defer db.Close()

			password, err := readPassword(cmd.InOrStdin(), cmd.ErrOrStderr())
			if err != nil {
				return err
			}

			err = service.NewAuth(db).WithAudit(service.NewAudit(db)).SetPassword(cmd.Context(), args[0], password)
			if errors.Is(err, store.ErrNotFound) {
				return fmt.Errorf("no user named %q", args[0])
			}
			if err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "new passphrase set for %s; they were logged out everywhere\n", args[0])
			return nil
		},
	}
}

// newUserReset2FACmd turns 2FA off from the machine, for someone who lost
// both their phone and their recovery codes.
func newUserReset2FACmd() *cobra.Command {
	return &cobra.Command{
		Use:   "reset-2fa <username>",
		Short: "Turn off two-factor login for an account",
		Long: "Turn off two-factor login and log the account out everywhere, for someone\n" +
			"who lost their phone and their recovery codes. The passphrase stays the same.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgPath, _ := cmd.Flags().GetString("config")
			cfg, err := config.Load(cfgPath)
			if err != nil {
				return err
			}
			db, err := store.Open(cmd.Context(), cfg.DBPath())
			if err != nil {
				return err
			}
			defer db.Close()

			err = service.NewAuth(db).WithAudit(service.NewAudit(db)).ResetTwoFactor(cmd.Context(), args[0])
			if errors.Is(err, store.ErrNotFound) {
				return fmt.Errorf("no user named %q", args[0])
			}
			if errors.Is(err, service.ErrTwoFactorOff) {
				return fmt.Errorf("%s doesn't have two-factor login on", args[0])
			}
			if err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "two-factor login is off for %s; they were logged out everywhere\n", args[0])
			return nil
		},
	}
}

// readPassword prompts twice with echo off when in is a terminal, or reads
// one line when input is piped. Prompts go to prompt (stderr), so stdout
// stays clean for scripts.
func readPassword(in io.Reader, prompt io.Writer) (string, error) {
	f, isFile := in.(*os.File)
	if !isFile || !term.IsTerminal(int(f.Fd())) {
		line, err := bufio.NewReader(in).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return "", fmt.Errorf("read password: %w", err)
		}

		return strings.TrimRight(line, "\r\n"), nil
	}

	fd := int(f.Fd())
	fmt.Fprint(prompt, "Password: ")
	first, err := term.ReadPassword(fd)
	fmt.Fprintln(prompt)
	if err != nil {
		return "", fmt.Errorf("read password: %w", err)
	}
	fmt.Fprint(prompt, "Confirm password: ")
	second, err := term.ReadPassword(fd)
	fmt.Fprintln(prompt)
	if err != nil {
		return "", fmt.Errorf("read password: %w", err)
	}

	if string(first) != string(second) {
		return "", errors.New("passwords do not match")
	}

	return string(first), nil
}
