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
    "encoding/json"

    "github.com/jackc/pgx/v5/pgxpool"

    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/platform/auth"
    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/platform/config"
    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/practice/handler"
    practicepostgres "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/practice/repository/postgres"
    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/practice/routes"
    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/practice/service"
)

// main menjalankan Practice Session Service.
func main() {
    if err := run(); err != nil {
        slog.Error("practice service stopped", "error", err)
        os.Exit(1)
    }
}

// run menyiapkan dependency dan menjalankan HTTP server.
func run() error {
    // Memuat konfigurasi environment.
    cfg, err := config.Load()
    if err != nil {
        return err
    }

    httpAddr := os.Getenv("PRACTICE_HTTP_ADDR")
    if httpAddr == "" {
        httpAddr = ":8082"
    }

    // Membuat context untuk mengelola lifecycle service.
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

    // Membuat connection pool PostgreSQL.
    dbPool, err := pgxpool.New(rootCtx, cfg.DatabaseURL)
    if err != nil {
        return fmt.Errorf("create database pool: %w", err)
    }
    defer dbPool.Close()

    // Memastikan database dapat diakses sebelum server dijalankan.
    pingCtx, cancelPing := context.WithTimeout(
        rootCtx,
        5*time.Second,
    )
    defer cancelPing()

    if err := dbPool.Ping(pingCtx); err != nil {
        return fmt.Errorf("connect to database: %w", err)
    }

    // Membuat repository untuk data sesi latihan.
    sessionRepo := practicepostgres.NewSessionRepository(dbPool)

    // Membuat service untuk aturan bisnis sesi latihan.
    sessionService := service.NewSessionService(sessionRepo)

    // Membuat handler untuk HTTP request sesi latihan.
    sessionHandler := handler.NewSessionHandler(sessionService)

    // Mendaftarkan endpoint Practice Session.
    mux := http.NewServeMux()
    routes.Register(mux, sessionHandler)

    // Menambahkan endpoint health check.
    mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
        writeHealthResponse(w, http.StatusOK, "ok")
    })

    // Menambahkan endpoint readiness check.
    mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
        if err := dbPool.Ping(r.Context()); err != nil {
            writeHealthResponse(
                w,
                http.StatusServiceUnavailable,
                "database unavailable",
            )
            return
        }

        writeHealthResponse(w, http.StatusOK, "ready")
    })

    // Membuat HTTP server.
    server := &http.Server{
        Addr: httpAddr,
        Handler: securityMiddleware.Wrap(mux),
        ReadHeaderTimeout: 5 * time.Second,
    }

    serverErrors := make(chan error, 1)

    // Menjalankan HTTP server.
    go func() {
        slog.Info("practice service starting", "address", httpAddr)
        serverErrors <- server.ListenAndServe()
    }()

    // Menunggu server berhenti atau menerima sinyal shutdown.
    select {
    case err := <-serverErrors:
        if errors.Is(err, http.ErrServerClosed) {
            return nil
        }

        return fmt.Errorf("HTTP server failed: %w", err)

    case <-rootCtx.Done():
        slog.Info("shutting down practice service")
    }

    // Menyelesaikan request aktif sebelum proses dihentikan.
    shutdownCtx, cancelShutdown := context.WithTimeout(
        context.Background(),
        10*time.Second,
    )
    defer cancelShutdown()

    return server.Shutdown(shutdownCtx)
}

// writeHealthResponse mengirimkan status health dalam format JSON.
func writeHealthResponse(
    w http.ResponseWriter,
    statusCode int,
    status string,
) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(statusCode)

    _ = json.NewEncoder(w).Encode(map[string]string{
        "status": status,
    })
}