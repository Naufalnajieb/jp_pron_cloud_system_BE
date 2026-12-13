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
	Fail(ctx context.Context, id string, message string) (*model.SpeechAssessment, error)
}

// AssessmentWorker menjalankan pemrosesan antrean penilaian audio.
type AssessmentWorker struct {
	repository   AssessmentRepository
	audioStorage storage.AudioStorage
	processor    processor.Processor
	pollInterval time.Duration
	logger       *slog.Logger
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
		repository:   repo,
		audioStorage: audioStorage,
		processor:    audioProcessor,
		pollInterval: pollInterval,
		logger:       logger,
	}
}

// markFailed mengubah assessment menjadi failed setelah pemrosesan mengalami error.
func (w *AssessmentWorker) markFailed(
	ctx context.Context,
	assessmentID string,
	cause error,
) error {
	_, err := w.repository.Fail(ctx, assessmentID, cause.Error())
	if err != nil {
		return fmt.Errorf(
			"processing failed: %v; marking assessment failed: %w",
			cause,
			err,
		)
	}

	w.logger.Warn(
		"assessment processing failed",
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

	// Membuka file audio berdasarkan object key dari database.
	audioFile, err := w.audioStorage.Open(ctx, assessment.AudioKey)
	if err != nil {
		if err := w.markFailed(ctx, assessment.ID, fmt.Errorf("open audio: %w", err)); err != nil {
			return true, err
		}

		return true, nil
	}

	// Menyerahkan stream audio ke processor.
	result, processErr := w.processor.Process(ctx, assessment, audioFile)

	// Menutup file setelah processor selesai membaca audio.
	closeErr := audioFile.Close()
	if processErr == nil && closeErr != nil {
		processErr = fmt.Errorf("close audio file: %w", closeErr)
	}

	if processErr != nil {
		if err := w.markFailed(ctx, assessment.ID, processErr); err != nil {
			return true, err
		}

		return true, nil
	}

	// Menyimpan hasil analisis dan mengubah status menjadi completed.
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

	for {
		if ctx.Err() != nil {
			w.logger.Info("speech worker stopped")
			return nil
		}

		processed, err := w.ProcessNext(ctx)
		if err != nil {
			return err
		}

		if processed {
			continue
		}

		// Menunggu sebelum memeriksa antrean kembali jika belum ada pekerjaan.
		timer := time.NewTimer(w.pollInterval)

		select {
		case <-ctx.Done():
			timer.Stop()
			w.logger.Info("speech worker stopped")
			return nil

		case <-timer.C:
		}
	}
}
