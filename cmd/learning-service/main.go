package main

import (
    "context"
    "errors"
    "log/slog"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/jackc/pgx/v5/pgxpool"

    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/platform/auth"
    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/learning/handler"
    postgresRepo "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/learning/repository/postgres"
    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/learning/routes"
    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/learning/service"
    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/platform/config"
)

func main() {
    if err := run(); err != nil {
        slog.Error("learning service stopped", "error", err)
        os.Exit(1)
    }
}

func run() error {
    cfg, err := config.Load()
    if err != nil {
        return err
    }

    rootCtx, stop := signal.NotifyContext(
        context.Background(),
        os.Interrupt,
        syscall.SIGTERM,
    )
    defer stop()

    // Membuat middleware autentikasi dan CORS.
    securityMiddleware, err := auth.NewMiddlewareFromEnv(rootCtx)
    if err != nil {
        return err
    }

    dbPool, err := pgxpool.New(rootCtx, cfg.DatabaseURL)
    if err != nil {
        return err
    }
    defer dbPool.Close()

    pingCtx, cancelPing := context.WithTimeout(
        rootCtx,
        5*time.Second,
    )
    defer cancelPing()

    if err := dbPool.Ping(pingCtx); err != nil {
        return err
    }

    slog.Info("database connection established")

    // Dependency injection.
    exerciseRepo := postgresRepo.NewExerciseRepository(dbPool)

    exerciseService := service.NewExerciseService(
        exerciseRepo,
    )

    exerciseHandler := handler.NewExerciseHandler(
        exerciseService,
    )

    // HTTP routing.
    mux := http.NewServeMux()

    routes.RegisterRoutes(
        mux,
        exerciseHandler,
    )

    mux.HandleFunc("GET /healthz", func(
        w http.ResponseWriter,
        r *http.Request,
    ) {
        w.WriteHeader(http.StatusOK)
        _, _ = w.Write([]byte(`{"status":"ok"}`))
    })

    mux.HandleFunc("GET /readyz", func(
        w http.ResponseWriter,
        r *http.Request,
    ) {
        if err := dbPool.Ping(r.Context()); err != nil {
            http.Error(
                w,
                `{"status":"not_ready"}`,
                http.StatusServiceUnavailable,
            )
            return
        }

        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusOK)
        _, _ = w.Write([]byte(`{"status":"ready"}`))
    })

    server := &http.Server{
        Addr: cfg.HTTPAddr,
        Handler: securityMiddleware.Wrap(mux),
        ReadHeaderTimeout: 5 * time.Second,
    }

    serverErrors := make(chan error, 1)

    go func() {
        slog.Info(
            "learning service starting",
            "address", cfg.HTTPAddr,
        )

        serverErrors <- server.ListenAndServe()
    }()

    select {
    case err := <-serverErrors:
        if errors.Is(err, http.ErrServerClosed) {
            return nil
        }
        return err

    case <-rootCtx.Done():
        slog.Info("shutting down learning service")
    }

    shutdownCtx, cancelShutdown := context.WithTimeout(
        context.Background(),
        10*time.Second,
    )
    defer cancelShutdown()

    return server.Shutdown(shutdownCtx)
}