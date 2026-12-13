package main

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/practice/handler"
    practicepostgres "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/practice/repository/postgres"
    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/practice/routes"
    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/practice/service"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/joho/godotenv"
)

// main menjalankan Practice Session Service.
func main() {
    if err := run(); err != nil {
        log.Fatal(err)
    }
}

// run menyiapkan seluruh dependency dan menjalankan HTTP server.
func run() error {
    // Memuat konfigurasi dari file .env.
    if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
        return fmt.Errorf("failed to load environment: %w", err)
    }

    // Mengambil alamat database dari environment variable.
    databaseURL := os.Getenv("DATABASE_URL")
    if databaseURL == "" {
        return errors.New("DATABASE_URL environment variable is required")
    }

    // Menentukan alamat HTTP khusus Practice Session Service.
    httpAddr := os.Getenv("PRACTICE_HTTP_ADDR")
    if httpAddr == "" {
        httpAddr = ":8082"
    }

    // Membuat context untuk mengelola koneksi database.
    ctx := context.Background()

    // Membuat connection pool PostgreSQL.
    dbPool, err := pgxpool.New(ctx, databaseURL)
    if err != nil {
        return fmt.Errorf("failed to create database connection pool: %w", err)
    }
    defer dbPool.Close()

    // Memastikan database dapat diakses sebelum server dijalankan.
    if err := dbPool.Ping(ctx); err != nil {
        return fmt.Errorf("failed to connect to database: %w", err)
    }

    log.Println("Connected to PostgreSQL")

    // Membuat repository untuk mengakses data sesi latihan.
    sessionRepository := practicepostgres.NewSessionRepository(dbPool)

    // Membuat service yang menjalankan aturan bisnis sesi latihan.
    sessionService := service.NewSessionService(sessionRepository)

    // Membuat handler untuk menangani HTTP request.
    sessionHandler := handler.NewSessionHandler(sessionService)

    // Membuat HTTP router.
    mux := http.NewServeMux()

    // Mendaftarkan endpoint Practice Session.
    routes.Register(mux, sessionHandler)

    // Menambahkan endpoint untuk memeriksa kondisi service.
    mux.HandleFunc("GET /healthz", healthHandler)

    // Menambahkan endpoint untuk memeriksa kesiapan database.
    mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
        if err := dbPool.Ping(r.Context()); err != nil {
            writeHealthResponse(w, http.StatusServiceUnavailable, "database unavailable")
            return
        }

        writeHealthResponse(w, http.StatusOK, "ready")
    })

    // Membuat HTTP server dengan timeout untuk header request.
    server := &http.Server{
        Addr:              httpAddr,
        Handler:           mux,
        ReadHeaderTimeout: 5 * time.Second,
    }

    // Membuat context yang menerima sinyal penghentian aplikasi.
    shutdownContext, stop := signal.NotifyContext(
        context.Background(),
        os.Interrupt,
        syscall.SIGTERM,
    )
    defer stop()

    // Menjalankan HTTP server pada goroutine terpisah.
    serverError := make(chan error, 1)

    go func() {
        log.Printf("Practice Session Service running on %s", httpAddr)
        serverError <- server.ListenAndServe()
    }()

    // Menunggu server berhenti atau menerima sinyal shutdown.
    select {
    case err := <-serverError:
        if errors.Is(err, http.ErrServerClosed) {
            return nil
        }

        return fmt.Errorf("HTTP server failed: %w", err)

    case <-shutdownContext.Done():
        log.Println("Shutting down Practice Session Service")

        // Memberikan waktu maksimal untuk menyelesaikan request aktif.
        shutdownCtx, cancel := context.WithTimeout(
            context.Background(),
            10*time.Second,
        )
        defer cancel()

        if err := server.Shutdown(shutdownCtx); err != nil {
            return fmt.Errorf("failed to shutdown HTTP server: %w", err)
        }

        log.Println("Practice Session Service stopped")
        return nil
    }
}

// healthHandler memberikan informasi bahwa HTTP server sedang berjalan.
func healthHandler(w http.ResponseWriter, r *http.Request) {
    writeHealthResponse(w, http.StatusOK, "ok")
}

// writeHealthResponse mengirimkan status health dalam format JSON.
func writeHealthResponse(w http.ResponseWriter, statusCode int, status string) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(statusCode)

    _ = json.NewEncoder(w).Encode(map[string]string{
        "status": status,
    })
}