// Command api runs the BugTrack REST API.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/yantinurhayati21/bugtrack/backend/internal/api"
	"github.com/yantinurhayati21/bugtrack/backend/internal/auth"
	"github.com/yantinurhayati21/bugtrack/backend/internal/config"
	"github.com/yantinurhayati21/bugtrack/backend/internal/db"
	"github.com/yantinurhayati21/bugtrack/backend/internal/demo"
	"github.com/yantinurhayati21/bugtrack/backend/internal/seed"
	"github.com/yantinurhayati21/bugtrack/backend/internal/store"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Connect(ctx, cfg.DatabaseURL, log)
	if err != nil {
		return err
	}
	defer pool.Close()
	st := store.New(pool)

	setup := func(ctx context.Context) error {
		if err := db.Migrate(ctx, pool); err != nil {
			return err
		}
		if !cfg.SeedDemo {
			return nil
		}
		seeded, err := seed.Run(ctx, st)
		if err != nil {
			return err
		}
		if seeded {
			log.Info("demo data created", "email", seed.DemoEmail)
		}
		return nil
	}
	// Listen before the database is ready: a serverless host gives up on a
	// server that does not accept connections within seconds, and a daily
	// reset can take longer. Until setup is done every request gets a 503.
	var ready atomic.Bool
	router := api.NewRouter(api.Deps{
		Store:       st,
		Tokens:      auth.NewTokenManager(cfg.JWTSecret, 24*time.Hour),
		Logger:      log,
		CORSOrigins: cfg.CORSOrigins,
	})
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ready.Load() {
			router.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Retry-After", "5")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"status":"starting"}`))
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("api listening", "addr", srv.Addr, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	if cfg.DemoResetDaily {
		err = demo.Start(ctx, pool, time.FixedZone("WIB", 7*3600), setup, log)
	} else {
		err = setup(ctx)
	}
	if err != nil {
		return err
	}
	ready.Store(true)

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}
	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
