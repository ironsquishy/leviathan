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
	"github.com/ironsquishy/leviathan/internal/server"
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

			return runServer(ctx, cfg, cmd)
		},
	}

	cmd.Flags().String("addr", "", "address to listen on (overrides config)")
	return cmd
}

func runServer(ctx context.Context, cfg config.Config, cmd *cobra.Command) error {
	log := cmd.ErrOrStderr()

	if err := cfg.EnsureDataDir(); err != nil {
		return fmt.Errorf("create data dir: %w", err)
	}

	db, err := store.Open(ctx, cfg.DBPath())
	if err != nil {
		return err
	}

	defer db.Close()

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           server.New(db),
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
