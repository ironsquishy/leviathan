package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/ironsquishy/leviathan/internal/auth"
	"github.com/ironsquishy/leviathan/internal/config"
	"github.com/ironsquishy/leviathan/internal/docker"
	"github.com/ironsquishy/leviathan/internal/games"
	"github.com/ironsquishy/leviathan/internal/graph"
	"github.com/ironsquishy/leviathan/internal/hoststats"
	"github.com/ironsquishy/leviathan/internal/server"
	"github.com/ironsquishy/leviathan/internal/service"
	"github.com/ironsquishy/leviathan/internal/store"
	"github.com/spf13/cobra"
)

func newServeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the Leviathan web server",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgPath, _ := cmd.Flags().GetString("config")

			cfg, err := config.Load(cfgPath)

			if err != nil {
				return err
			}

			// An explicit --addr beats the config file and env vars.
			if cmd.Flags().Changed("addr") {
				cfg.Addr, _ = cmd.Flags().GetString("addr")
			}

			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)

			defer stop()

			dev, _ := cmd.Flags().GetBool("dev")

			return runServer(ctx, cfg, dev, cmd)
		},
	}

	cmd.Flags().String("addr", "", "address to listen on (overrides config)")
	cmd.Flags().Bool("dev", false, "enable GraphQL introspection and playground")
	return cmd
}

func runServer(ctx context.Context, cfg config.Config, dev bool, cmd *cobra.Command) error {
	log := cmd.ErrOrStderr()

	if err := cfg.EnsureDataDir(); err != nil {
		return fmt.Errorf("create data dir: %w", err)
	}

	// Games added as YAML files, on top of the built-in ones. Before the
	// store and Docker, so a broken file stops startup with a clear error.
	extra, err := games.LoadDir(cfg.GamesDir())
	if err != nil {
		return fmt.Errorf("load game templates from %s: %w", cfg.GamesDir(), err)
	}
	if len(extra) > 0 {
		fmt.Fprintf(log, "loaded extra games: %s\n", strings.Join(extra, ", "))
	}

	db, err := store.Open(ctx, cfg.DBPath())
	if err != nil {
		return err
	}

	defer db.Close()

	// The key that encrypts two-factor secrets, created on the first start.
	box, err := auth.OpenBox(cfg.SecretKeyPath())
	if err != nil {
		return err
	}

	// The audit log, and a daily clean-up of entries past AuditRetention.
	audit := service.NewAudit(db)
	go pruneAuditLog(ctx, audit, log)

	// Clear out sessions that expired while the server was down.
	if n, err := db.DeleteExpiredSessions(ctx, time.Now()); err != nil {
		return err
	} else if n > 0 {
		fmt.Fprintf(log, "removed %d expired sessions\n", n)
	}

	dk, err := docker.New()
	if err != nil {
		return err
	}

	defer dk.Close()

	// Docker may start after Leviathan, so a failed ping is a warning, not
	// a reason to stop. /api/health keeps reporting the current state.
	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	dockerErr := dk.PingContext(pingCtx)
	cancel()
	if dockerErr != nil {
		fmt.Fprintf(log, "warning: docker unavailable, game servers can't be managed: %v\n", dockerErr)
	}
	modsDir, err := cfg.ModsDir()
	if err != nil {
		return err
	}
	servers := service.NewServers(db, dk).WithModsRoot(modsDir).WithAudit(audit)
	if dockerErr == nil {
		go syncDocker(ctx, servers, log)
	}

	proxies, err := cfg.ProxyPrefixes()
	if err != nil {
		return err
	}

	twoFactor := service.NewTwoFactor(db, box).WithAudit(audit)

	// Measure the machine in the background for as long as we run.
	host := service.NewHost(hoststats.NewReader(cfg.DataDir))
	go host.Run(ctx)

	// Save a minute-by-minute history of it and of the game servers.
	history := service.NewHistory(db, host, docker.NewMeter(dk))
	go history.Run(ctx)

	deps := server.Deps{
		DB:     db,
		Docker: dk,
		Auth:   service.NewAuth(db).WithAudit(audit).WithTwoFactor(twoFactor),
		Mods:   servers,
		GraphQL: graph.NewHandler(&graph.Resolver{
			Users:   service.NewUsers(db).WithAudit(audit),
			Servers: servers,
			Audit:   audit,

			TwoFactor: twoFactor,
			Host:      host,
			History:   history,

			PublicAddress: cfg.PublicAddress,
		}, graph.Options{Dev: dev}),
		// Browsers only send Secure cookies over HTTPS, so plain-http dev
		// logins need this off. In production, put Leviathan behind HTTPS.
		SecureCookies: !dev,

		TrustedProxies: proxies,
	}
	if dev {
		deps.Playground = graph.NewPlayground("/graphql")
		fmt.Fprintln(log, "dev mode: GraphQL playground at /graphql (do not expose publicly)")
	}

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           server.New(deps),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)

	go func() {
		fmt.Fprintf(log, "leviathan listening on %s (data: %s)\n", cfg.Addr, cfg.DataDir)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err

	case <-ctx.Done():
		fmt.Fprintln(log, "shutting down...")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// pruneAuditLog deletes old audit entries now and then once a day, until
// ctx ends.
func pruneAuditLog(ctx context.Context, audit *service.Audit, log io.Writer) {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	for {
		if n, err := audit.Prune(ctx); err != nil {
			fmt.Fprintf(log, "warning: audit log clean-up failed: %v\n", err)
		} else if n > 0 {
			fmt.Fprintf(log, "removed %d audit entries older than %d days\n", n, int(service.AuditRetention.Hours()/24))
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// syncDocker recreates missing containers and reports stray ones. It runs
// in the background, because a recreate may download the game's image.
func syncDocker(ctx context.Context, servers *service.Servers, log io.Writer) {
	report, err := servers.Sync(ctx)
	if err != nil {
		fmt.Fprintf(log, "warning: docker sync failed: %v\n", err)
		return
	}
	for _, name := range report.Recreated {
		fmt.Fprintf(log, "sync: recreated missing container for %s\n", name)
	}
	for _, name := range report.Orphans {
		fmt.Fprintf(log, "sync: container %s has no server; remove it by hand if unneeded\n", name)
	}
	for _, err := range report.Failed {
		fmt.Fprintf(log, "sync: %v\n", err)
	}
}
