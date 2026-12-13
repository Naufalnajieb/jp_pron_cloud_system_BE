package main

import (
    "context"
    "errors"
    "log/slog"
    "net/http"
    "os"
    "os/signal"
    "strings"
    "syscall"
    "time"

    "github.com/jackc/pgx/v5/pgxpool"

    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/handler"
    assessmentpostgres "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/repository/postgres"
    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/routes"
    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/service"
    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/platform/config"
)

// main menjalankan Speech Assessment Service.
func main() {
    if err := run(); err != nil {
        slog.Error("assessment service stopped", "error", err)
        os.Exit(1)
    }
}

// run menyiapkan dependency dan menjalankan HTTP server.
func run() error {
    // Memuat konfigurasi dari environment dan file .env.
    cfg, err := config.Load()
    if err != nil {
        return err
    }

    // Menentukan alamat HTTP khusus Assessment Service.
    httpAddr := strings.TrimSpace(os.Getenv("ASSESSMENT_HTTP_ADDR"))
    if httpAddr == "" {
        httpAddr = ":8083"
    }

    // Membuat context untuk mengelola lifecycle service.
    rootCtx, stop := signal.NotifyContext(
        context.Background(),
        os.Interrupt,
        syscall.SIGTERM,
    )
    defer stop()

    // Membuat connection pool PostgreSQL.
    dbPool, err := pgxpool.New(rootCtx, cfg.DatabaseURL)
    if err != nil {
        return err
    }
    defer dbPool.Close()

    // Memastikan koneksi database tersedia sebelum HTTP server dijalankan.
    pingCtx, cancelPing := context.WithTimeout(
        rootCtx,
        5*time.Second,
    )
    defer cancelPing()

    if err := dbPool.Ping(pingCtx); err != nil {
        return err
    }

    slog.Info("database connection established")

    // Membuat repository untuk menyimpan data penilaian.
    assessmentRepo := assessmentpostgres.NewAssessmentRepository(dbPool)

    // Membuat service yang menjalankan aturan bisnis penilaian.
    assessmentService := service.NewAssessmentService(assessmentRepo)

    // Membuat HTTP handler untuk menerima request.
    assessmentHandler := handler.NewAssessmentHandler(assessmentService)

    // Membuat HTTP router.
    mux := http.NewServeMux()

    // Mendaftarkan endpoint Speech Assessment.
    routes.RegisterRoutes(mux, assessmentHandler)

    // Menambahkan endpoint untuk memeriksa kondisi HTTP server.
    mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusOK)
        _, _ = w.Write([]byte(`{"status":"ok"}`))
    })

    // Menambahkan endpoint untuk memeriksa kesiapan database.
    mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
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

    // Membuat HTTP server dengan timeout untuk header request.
    server := &http.Server{
        Addr:              httpAddr,
        Handler:           mux,
        ReadHeaderTimeout: 5 * time.Second,
    }

    // Menyiapkan channel untuk menerima error dari HTTP server.
    serverErrors := make(chan error, 1)

    // Menjalankan HTTP server pada goroutine terpisah.
    go func() {
        slog.Info(
            "assessment service starting",
            "address", httpAddr,
        )

        serverErrors <- server.ListenAndServe()
    }()

    // Menunggu server berhenti atau menerima sinyal shutdown.
    select {
    case err := <-serverErrors:
        if errors.Is(err, http.ErrServerClosed) {
            return nil
        }

        return err

    case <-rootCtx.Done():
        slog.Info("shutting down assessment service")
    }

    // Memberikan waktu untuk menyelesaikan request yang masih aktif.
    shutdownCtx, cancelShutdown := context.WithTimeout(
        context.Background(),
        10*time.Second,
    )
    defer cancelShutdown()

    return server.Shutdown(shutdownCtx)
}