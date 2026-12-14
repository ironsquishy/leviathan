package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ironsquishy/leviathan/internal/config"
	"github.com/ironsquishy/leviathan/internal/docker"
	"github.com/ironsquishy/leviathan/internal/graph"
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

	db, err := store.Open(ctx, cfg.DBPath())
	if err != nil {
		return err
	}

	defer db.Close()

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
	if err := dk.PingContext(pingCtx); err != nil {
		fmt.Fprintf(log, "warning: docker unavailable, game servers can't be managed: %v\n", err)
	}
	cancel()

	deps := server.Deps{
		DB:     db,
		Docker: dk,
		Auth:   service.NewAuth(db),
		GraphQL: graph.NewHandler(&graph.Resolver{
			Users:   service.NewUsers(db),
			Servers: service.NewServers(db, dk),
		}, graph.Options{Dev: dev}),
		// Browsers only send Secure cookies over HTTPS, so plain-http dev
		// logins need this off. In production, put Leviathan behind HTTPS.
		SecureCookies: !dev,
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
