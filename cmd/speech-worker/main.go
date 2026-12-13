package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/processor"
	assessmentpostgres "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/repository/postgres"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/worker"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/platform/config"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/platform/storage"
)

// main menjalankan Speech Worker.
func main() {
	if err := run(); err != nil {
		slog.Error("speech worker stopped", "error", err)
		os.Exit(1)
	}
}

// run menyiapkan dependency dan menjalankan worker.
func run() error {
	// Memuat konfigurasi environment dan file .env.
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Membaca interval pemeriksaan antrean.
	pollInterval := 2 * time.Second
	if value := strings.TrimSpace(
		os.Getenv("SPEECH_WORKER_POLL_INTERVAL"),
	); value != "" {
		pollInterval, err = time.ParseDuration(value)
		if err != nil || pollInterval <= 0 {
			return fmt.Errorf("invalid SPEECH_WORKER_POLL_INTERVAL")
		}
	}

	// Membuat context untuk mengelola lifecycle worker.
	rootCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// Membuat connection pool PostgreSQL.
	dbPool, err := pgxpool.New(rootCtx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("create database pool: %w", err)
	}
	defer dbPool.Close()

	// Memastikan koneksi database tersedia.
	pingCtx, cancelPing := context.WithTimeout(
		rootCtx,
		5*time.Second,
	)
	defer cancelPing()

	if err := dbPool.Ping(pingCtx); err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}

	slog.Info("database connection established")

	// Membuat repository untuk mengambil dan memperbarui assessment.
	assessmentRepo := assessmentpostgres.NewAssessmentRepository(dbPool)
	// Menentukan direktori penyimpanan audio lokal.
	audioStorageDir := strings.TrimSpace(os.Getenv("AUDIO_STORAGE_LOCAL_DIR"))
	if audioStorageDir == "" {
		audioStorageDir = "var"
	}

	// Membuat local audio storage untuk membaca rekaman pengguna.
	audioStorage, err := storage.NewLocalAudioStorage(audioStorageDir)
	if err != nil {
		return err
	}

	// Membaca alamat Learning Service dan Pronunciada dari environment.
	learningServiceURL := strings.TrimSpace(os.Getenv("LEARNING_SERVICE_URL"))
	pronunciadaURL := strings.TrimSpace(os.Getenv("PRONUNCIADA_URL"))

	// Membuat processor yang menghubungkan audio dengan engine Pronunciada.
	audioProcessor, err := processor.NewPronunciadaProcessor(
		learningServiceURL,
		pronunciadaURL,
		nil,
	)
	if err != nil {
		return err
	}

	slog.Info("Pronunciada processor initialized")

	// Membuat worker dengan interval pemeriksaan antrean.
	assessmentWorker := worker.NewAssessmentWorker(
		assessmentRepo,
		audioStorage,
		audioProcessor,
		pollInterval,
		slog.Default(),
	)

	// Menjalankan worker sampai menerima sinyal shutdown.
	return assessmentWorker.Run(rootCtx)
}

// parsePositiveDuration disediakan untuk validasi interval jika diperlukan.
func parsePositiveDuration(value string) (time.Duration, error) {
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, err
	}

	if duration <= 0 {
		return 0, strconv.ErrSyntax
	}

	return duration, nil
}
