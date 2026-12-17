package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/platform/auth"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/platform/config"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/userprofile/handler"
	profilepostgres "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/userprofile/repository/postgres"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/userprofile/routes"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/userprofile/service"
)

func main() {
	if err := run(); err != nil {
		slog.Error("user profile service stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	httpAddr := os.Getenv("USER_PROFILE_HTTP_ADDR")
	if httpAddr == "" {
		httpAddr = ":8085"
	}

	rootCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	securityMiddleware, err := auth.NewMiddlewareFromEnv(rootCtx)
	if err != nil {
		return err
	}

	dbPool, err := pgxpool.New(rootCtx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("create database pool: %w", err)
	}
	defer dbPool.Close()

	pingCtx, cancelPing := context.WithTimeout(rootCtx, 5*time.Second)
	defer cancelPing()

	if err := dbPool.Ping(pingCtx); err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}

	profileRepo := profilepostgres.NewUserProfileRepository(dbPool)
	profileService := service.NewUserProfileService(profileRepo)
	profileHandler := handler.NewUserProfileHandler(profileService)

	mux := http.NewServeMux()
	routes.Register(mux, profileHandler)

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := dbPool.Ping(r.Context()); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"status":"not_ready"}`))
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	})

	server := &http.Server{
		Addr:              httpAddr,
		Handler:           securityMiddleware.Wrap(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	serverErrors := make(chan error, 1)

	go func() {
		slog.Info("user profile service starting", "address", httpAddr)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("HTTP server failed: %w", err)

	case <-rootCtx.Done():
		slog.Info("shutting down user profile service")
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancelShutdown()

	return server.Shutdown(shutdownCtx)
}