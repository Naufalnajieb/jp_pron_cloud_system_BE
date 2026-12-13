package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/model"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/processor"
)

// AssessmentRepository mendefinisikan operasi repository yang dibutuhkan worker.
type AssessmentRepository interface {
	ClaimNextQueued(ctx context.Context) (*model.SpeechAssessment, error)
	Complete(
		ctx context.Context,
		id string,
		result model.AssessmentResult,
	) (*model.SpeechAssessment, error)
	Fail(
		ctx context.Context,
		id string,
		message string,
	) (*model.SpeechAssessment, error)
}

// AssessmentWorker menjalankan pemrosesan antrean penilaian audio.
type AssessmentWorker struct {
	repository   AssessmentRepository
	processor    processor.Processor
	pollInterval time.Duration
	logger       *slog.Logger
}

// NewAssessmentWorker membuat worker dengan dependency yang dibutuhkan.
func NewAssessmentWorker(
	repo AssessmentRepository,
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
		processor:    audioProcessor,
		pollInterval: pollInterval,
		logger:       logger,
	}
}

// ProcessNext mengambil dan memproses satu assessment dari antrean.
func (w *AssessmentWorker) ProcessNext(ctx context.Context) (bool, error) {
	assessment, err := w.repository.ClaimNextQueued(ctx)
	if err != nil {
		return false, fmt.Errorf("claim queued assessment: %w", err)
	}

	if assessment == nil {
		return false, nil
	}

	// Menjalankan processor untuk menganalisis audio.
	result, processErr := w.processor.Process(ctx, assessment)
	if processErr != nil {
		_, failErr := w.repository.Fail(
			ctx,
			assessment.ID,
			processErr.Error(),
		)
		if failErr != nil {
			return true, fmt.Errorf(
				"processing failed: %v; marking assessment failed: %w",
				processErr,
				failErr,
			)
		}

		w.logger.Warn(
			"assessment processing failed",
			"assessment_id", assessment.ID,
			"error", processErr,
		)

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

// Run menjalankan worker secara terus-menerus sampai context dibatalkan.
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
