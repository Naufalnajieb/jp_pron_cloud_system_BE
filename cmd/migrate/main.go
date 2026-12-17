package main

import (
    "context"
    "fmt"
    "log/slog"
    "os"
    "os/signal"
    "path/filepath"
    "sort"
    "syscall"
    "time"

    "github.com/jackc/pgx/v5/pgxpool"

    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/platform/config"
)

// main menjalankan seluruh migration database yang belum diterapkan.
func main() {
    if err := run(); err != nil {
        slog.Error("migration failed", "error", err)
        os.Exit(1)
    }
}

// run menyiapkan koneksi dan menjalankan migration.
func run() error {
    cfg, err := config.Load()
    if err != nil {
        return err
    }

    ctx, stop := signal.NotifyContext(
        context.Background(),
        os.Interrupt,
        syscall.SIGTERM,
    )
    defer stop()

    dbPool, err := pgxpool.New(ctx, cfg.DatabaseURL)
    if err != nil {
        return fmt.Errorf("create database pool: %w", err)
    }
    defer dbPool.Close()

    pingCtx, cancelPing := context.WithTimeout(ctx, 10*time.Second)
    defer cancelPing()

    if err := dbPool.Ping(pingCtx); err != nil {
        return fmt.Errorf("connect to database: %w", err)
    }

    const createMigrationTable = `
        CREATE TABLE IF NOT EXISTS schema_migrations (
            migration_key TEXT PRIMARY KEY,
            applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
        )
    `

    if _, err := dbPool.Exec(ctx, createMigrationTable); err != nil {
        return fmt.Errorf("create migration table: %w", err)
    }

    files, err := collectMigrationFiles()
    if err != nil {
        return err
    }

    for _, file := range files {
        if err := applyMigration(ctx, dbPool, file); err != nil {
            return err
        }
    }

    slog.Info("database migrations completed", "files", len(files))
    return nil
}

// collectMigrationFiles mengurutkan migration berdasarkan dependency, lalu menjalankan seed.
func collectMigrationFiles() ([]string, error) {
    migrationOrder := []string{
        "learning",
        "practice",
        "assessment",
        "user_profile",
    }

    files := make([]string, 0)

    for _, serviceName := range migrationOrder {
        pattern := filepath.Join(
            "db",
            "migrations",
            serviceName,
            "*.up.sql",
        )

        serviceFiles, err := filepath.Glob(pattern)
        if err != nil {
            return nil, fmt.Errorf("find %s migrations: %w", serviceName, err)
        }

        sort.Strings(serviceFiles)
        files = append(files, serviceFiles...)
    }

    seedFiles, err := filepath.Glob(
        filepath.Join("db", "seeds", "*", "*.sql"),
    )
    if err != nil {
        return nil, fmt.Errorf("find seed files: %w", err)
    }

    sort.Strings(seedFiles)

    return append(files, seedFiles...), nil
}

// applyMigration menjalankan satu file SQL dan mencatatnya secara transaksional.
func applyMigration(
    ctx context.Context,
    dbPool *pgxpool.Pool,
    filePath string,
) error {
    migrationKey := filepath.ToSlash(filePath)

    connection, err := dbPool.Acquire(ctx)
    if err != nil {
        return fmt.Errorf("acquire database connection: %w", err)
    }
    defer connection.Release()

    tx, err := connection.Begin(ctx)
    if err != nil {
        return fmt.Errorf("begin migration transaction: %w", err)
    }
    defer tx.Rollback(ctx)

    var alreadyApplied bool

    err = tx.QueryRow(
        ctx,
        "SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE migration_key = $1)",
        migrationKey,
    ).Scan(&alreadyApplied)
    if err != nil {
        return fmt.Errorf("check migration %s: %w", migrationKey, err)
    }

    if alreadyApplied {
        slog.Info("migration already applied", "migration", migrationKey)
        return nil
    }

    sqlContent, err := os.ReadFile(filePath)
    if err != nil {
        return fmt.Errorf("read migration %s: %w", migrationKey, err)
    }

    results, err := tx.Conn().PgConn().Exec(
        ctx,
        string(sqlContent),
    ).ReadAll()
    if err != nil {
        return fmt.Errorf("execute migration %s: %w", migrationKey, err)
    }

    for _, result := range results {
        if result.Err != nil {
            return fmt.Errorf("execute migration %s: %w", migrationKey, result.Err)
        }
    }

    _, err = tx.Exec(
        ctx,
        "INSERT INTO schema_migrations (migration_key) VALUES ($1)",
        migrationKey,
    )
    if err != nil {
        return fmt.Errorf("record migration %s: %w", migrationKey, err)
    }

    if err := tx.Commit(ctx); err != nil {
        return fmt.Errorf("commit migration %s: %w", migrationKey, err)
    }

    slog.Info("migration applied", "migration", migrationKey)
    return nil
}