package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/platform/auth"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/platform/config"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/progress/handler"
	progresspostgres "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/progress/repository/postgres"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/progress/routes"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/progress/service"
)

// main menjalankan Progress Service.
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run menyiapkan dependency dan menjalankan HTTP server.
func run() error {
	// Memuat konfigurasi dari environment dan file .env.
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Menentukan alamat HTTP khusus Progress Service.
	httpAddr := os.Getenv("PROGRESS_HTTP_ADDR")
	if httpAddr == "" {
		httpAddr = ":8084"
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
		return fmt.Errorf("create database connection pool: %w", err)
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

	log.Println("Connected to PostgreSQL")

	// Membuat repository untuk membaca progres.
	progressRepository := progresspostgres.NewProgressRepository(dbPool)

	// Membuat service yang menjalankan aturan bisnis progres.
	progressService := service.NewProgressService(progressRepository)

	// Membuat HTTP handler untuk menangani request.
	progressHandler := handler.NewProgressHandler(progressService)

	// Membuat router dan mendaftarkan endpoint progres.
	mux := http.NewServeMux()
	routes.RegisterRoutes(mux, progressHandler)

	// Menambahkan endpoint untuk memeriksa kondisi service.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeHealthResponse(w, http.StatusOK, "ok")
	})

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
		Addr: httpAddr,
		Handler: securityMiddleware.Wrap(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Menyiapkan channel untuk menerima error dari HTTP server.
	serverErrors := make(chan error, 1)

	// Menjalankan HTTP server pada goroutine terpisah.
	go func() {
		log.Printf("Progress Service running on %s", httpAddr)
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
		log.Println("Shutting down Progress Service")
	}

	// Memberikan waktu untuk menyelesaikan request yang masih aktif.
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

	_, _ = fmt.Fprintf(w, `{"status":%q}`, status)
}
