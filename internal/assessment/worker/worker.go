package worker

import (
    "context"
    "fmt"
    "log/slog"
    "time"

    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/model"
    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/processor"
    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/platform/storage"
)

// AssessmentRepository mendefinisikan operasi repository yang dibutuhkan worker.
type AssessmentRepository interface {
    ClaimNextQueued(ctx context.Context) (*model.SpeechAssessment, error)
    Complete(ctx context.Context, id string, result model.AssessmentResult) (*model.SpeechAssessment, error)
    Retry(ctx context.Context, id string, message string) (*model.SpeechAssessment, error)
}

// AssessmentWorker menjalankan pemrosesan antrean penilaian audio.
type AssessmentWorker struct {
    repository AssessmentRepository
    audioStorage storage.AudioStorage
    processor processor.Processor
    pollInterval time.Duration
    logger *slog.Logger
}

// NewAssessmentWorker membuat worker dengan dependency yang dibutuhkan.
func NewAssessmentWorker(
    repo AssessmentRepository,
    audioStorage storage.AudioStorage,
    audioProcessor processor.Processor,
    pollInterval time.Duration,
    logger *slog.Logger,
) *AssessmentWorker {
    if pollInterval <= 0 {
        pollInterval = 2 * time.Second
    }

    if logger == nil {
        logger = slog.Default()
    }

    return &AssessmentWorker{
        repository: repo,
        audioStorage: audioStorage,
        processor: audioProcessor,
        pollInterval: pollInterval,
        logger: logger,
    }
}

// wait menghentikan sementara worker dan tetap mendukung graceful shutdown.
func (w *AssessmentWorker) wait(
    ctx context.Context,
    duration time.Duration,
) bool {
    timer := time.NewTimer(duration)
    defer timer.Stop()

    select {
    case <-ctx.Done():
        return false
    case <-timer.C:
        return true
    }
}

// markFailed menjadwalkan ulang assessment yang gagal diproses.
func (w *AssessmentWorker) markFailed(
    ctx context.Context,
    assessmentID string,
    cause error,
) error {
    updated, err := w.repository.Retry(
        ctx,
        assessmentID,
        cause.Error(),
    )
    if err != nil {
        return fmt.Errorf(
            "processing failed: %v; schedule retry: %w",
            cause,
            err,
        )
    }

    if updated.Status == model.StatusFailed {
        w.logger.Error(
            "assessment permanently failed after retries",
            "assessment_id", assessmentID,
            "error", cause,
        )
        return nil
    }

    w.logger.Warn(
        "assessment retry scheduled",
        "assessment_id", assessmentID,
        "error", cause,
    )

    return nil
}

// ProcessNext mengambil satu assessment dan memproses file audionya.
func (w *AssessmentWorker) ProcessNext(ctx context.Context) (bool, error) {
    assessment, err := w.repository.ClaimNextQueued(ctx)
    if err != nil {
        return false, fmt.Errorf("claim queued assessment: %w", err)
    }

    if assessment == nil {
        return false, nil
    }

    audioFile, err := w.audioStorage.Open(ctx, assessment.AudioKey)
    if err != nil {
        if retryErr := w.markFailed(ctx, assessment.ID, fmt.Errorf("open audio: %w", err)); retryErr != nil {
            return true, retryErr
        }

        return true, nil
    }

    result, processErr := w.processor.Process(
        ctx,
        assessment,
        audioFile,
    )

    closeErr := audioFile.Close()
    if processErr == nil && closeErr != nil {
        processErr = fmt.Errorf("close audio file: %w", closeErr)
    }

    if processErr != nil {
        if retryErr := w.markFailed(ctx, assessment.ID, processErr); retryErr != nil {
            return true, retryErr
        }

        return true, nil
    }

    _, err = w.repository.Complete(ctx, assessment.ID, result)
    if err != nil {
        return true, fmt.Errorf(
            "complete assessment %s: %w",
            assessment.ID,
            err,
        )
    }

    w.logger.Info(
        "assessment processing completed",
        "assessment_id", assessment.ID,
    )

    return true, nil
}

// Run menjalankan worker sampai context dibatalkan.
func (w *AssessmentWorker) Run(ctx context.Context) error {
    w.logger.Info(
        "speech worker started",
        "poll_interval", w.pollInterval.String(),
    )

    backoff := 2 * time.Second
    maxBackoff := 30 * time.Second

    for {
        if ctx.Err() != nil {
            w.logger.Info("speech worker stopped")
            return nil
        }

        processed, err := w.ProcessNext(ctx)
        if err != nil {
            w.logger.Error(
                "speech worker encountered an error",
                "error", err,
                "retry_in", backoff.String(),
            )

            if !w.wait(ctx, backoff) {
                w.logger.Info("speech worker stopped")
                return nil
            }

            if backoff < maxBackoff {
                backoff *= 2
                if backoff > maxBackoff {
                    backoff = maxBackoff
                }
            }

            continue
        }

        backoff = 2 * time.Second

        if !processed && !w.wait(ctx, w.pollInterval) {
            w.logger.Info("speech worker stopped")
            return nil
        }
    }
}