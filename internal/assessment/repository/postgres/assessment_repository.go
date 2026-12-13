package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AssessmentRepository menyimpan koneksi database untuk penilaian pelafalan.
type AssessmentRepository struct {
	db *pgxpool.Pool
}

// NewAssessmentRepository membuat repository penilaian dengan koneksi PostgreSQL.
func NewAssessmentRepository(db *pgxpool.Pool) *AssessmentRepository {
	return &AssessmentRepository{
		db: db,
	}
}

// scanAssessment mengubah satu baris hasil query menjadi model penilaian.
func scanAssessment(row pgx.Row) (*model.SpeechAssessment, error) {
	var assessment model.SpeechAssessment
	var recognizedText pgtype.Text
	var score pgtype.Float8
	var feedback []byte
	var processingError pgtype.Text
	var processedAt pgtype.Timestamptz

	err := row.Scan(
		&assessment.ID,
		&assessment.PracticeSessionID,
		&assessment.ExerciseID,
		&assessment.AudioKey,
		&assessment.Status,
		&recognizedText,
		&score,
		&feedback,
		&processingError,
		&assessment.SubmittedAt,
		&processedAt,
		&assessment.CreatedAt,
		&assessment.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if recognizedText.Valid {
		assessment.RecognizedText = &recognizedText.String
	}

	if score.Valid {
		assessment.PronunciationScore = &score.Float64
	}

	if feedback != nil {
		assessment.Feedback = json.RawMessage(feedback)
	}

	if processingError.Valid {
		assessment.ProcessingError = &processingError.String
	}

	if processedAt.Valid {
		assessment.ProcessedAt = &processedAt.Time
	}

	return &assessment, nil
}

// Create menyimpan permintaan penilaian baru dengan status queued.
func (r *AssessmentRepository) Create(
	ctx context.Context,
	input model.CreateAssessmentInput,
) (*model.SpeechAssessment, error) {
	const query = `
        INSERT INTO speech_assessments (
            practice_session_id,
            exercise_id,
            audio_key
        )
        VALUES ($1, $2, $3)
        RETURNING
            id,
            practice_session_id,
            exercise_id,
            audio_key,
            status,
            recognized_text,
            pronunciation_score,
            feedback,
            processing_error,
            submitted_at,
            processed_at,
            created_at,
            updated_at
    `

	return scanAssessment(
		r.db.QueryRow(
			ctx,
			query,
			input.PracticeSessionID,
			input.ExerciseID,
			input.AudioKey,
		),
	)
}

// GetByID mengambil data penilaian berdasarkan ID.
func (r *AssessmentRepository) GetByID(
	ctx context.Context,
	id string,
) (*model.SpeechAssessment, error) {
	const query = `
        SELECT
            id,
            practice_session_id,
            exercise_id,
            audio_key,
            status,
            recognized_text,
            pronunciation_score,
            feedback,
            processing_error,
            submitted_at,
            processed_at,
            created_at,
            updated_at
        FROM speech_assessments
        WHERE id = $1
    `

	assessment, err := scanAssessment(r.db.QueryRow(ctx, query, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, model.ErrNotFound
	}

	return assessment, err
}

// MarkProcessing mengubah status queued menjadi processing.
func (r *AssessmentRepository) MarkProcessing(
	ctx context.Context,
	id string,
) (*model.SpeechAssessment, error) {
	const query = `
        UPDATE speech_assessments
        SET
            status = 'processing',
            updated_at = NOW()
        WHERE id = $1
            AND status = 'queued'
        RETURNING
            id,
            practice_session_id,
            exercise_id,
            audio_key,
            status,
            recognized_text,
            pronunciation_score,
            feedback,
            processing_error,
            submitted_at,
            processed_at,
            created_at,
            updated_at
    `

	assessment, err := scanAssessment(r.db.QueryRow(ctx, query, id))
	if !errors.Is(err, pgx.ErrNoRows) {
		return assessment, err
	}

	// Memastikan kegagalan update disebabkan ID tidak ditemukan atau status tidak sesuai.
	_, lookupErr := r.GetByID(ctx, id)
	if lookupErr != nil {
		return nil, lookupErr
	}

	return nil, model.ErrInvalidStatus
}

// Complete menyimpan hasil penilaian dan mengubah status menjadi completed.
func (r *AssessmentRepository) Complete(
	ctx context.Context,
	id string,
	result model.AssessmentResult,
) (*model.SpeechAssessment, error) {
	const query = `
        UPDATE speech_assessments
        SET
            status = 'completed',
            recognized_text = NULLIF($2::text, ''),
            pronunciation_score = $3,
            feedback = $4::jsonb,
            processing_error = NULL,
            processed_at = NOW(),
            updated_at = NOW()
        WHERE id = $1
            AND status = 'processing'
        RETURNING
            id,
            practice_session_id,
            exercise_id,
            audio_key,
            status,
            recognized_text,
            pronunciation_score,
            feedback,
            processing_error,
            submitted_at,
            processed_at,
            created_at,
            updated_at
    `

	assessment, err := scanAssessment(
		r.db.QueryRow(
			ctx,
			query,
			id,
			result.RecognizedText,
			result.PronunciationScore,
			[]byte(result.Feedback),
		),
	)
	if !errors.Is(err, pgx.ErrNoRows) {
		return assessment, err
	}

	// Memastikan kegagalan update disebabkan ID tidak ditemukan atau status tidak sesuai.
	_, lookupErr := r.GetByID(ctx, id)
	if lookupErr != nil {
		return nil, lookupErr
	}

	return nil, model.ErrInvalidStatus
}

// Fail mencatat kegagalan pemrosesan penilaian.
func (r *AssessmentRepository) Fail(
	ctx context.Context,
	id string,
	message string,
) (*model.SpeechAssessment, error) {
	const query = `
        UPDATE speech_assessments
        SET
            status = 'failed',
            processing_error = $2,
            processed_at = NOW(),
            updated_at = NOW()
        WHERE id = $1
            AND status IN ('queued', 'processing')
        RETURNING
            id,
            practice_session_id,
            exercise_id,
            audio_key,
            status,
            recognized_text,
            pronunciation_score,
            feedback,
            processing_error,
            submitted_at,
            processed_at,
            created_at,
            updated_at
    `

	assessment, err := scanAssessment(
		r.db.QueryRow(ctx, query, id, message),
	)
	if !errors.Is(err, pgx.ErrNoRows) {
		return assessment, err
	}

	// Memastikan kegagalan update disebabkan ID tidak ditemukan atau status tidak sesuai.
	_, lookupErr := r.GetByID(ctx, id)
	if lookupErr != nil {
		return nil, lookupErr
	}

	return nil, model.ErrInvalidStatus
}

// ClaimNextQueued mengambil antrean dan memulihkan pekerjaan yang tertinggal.
func (r *AssessmentRepository) ClaimNextQueued(
    ctx context.Context,
) (*model.SpeechAssessment, error) {
    // Memulihkan pekerjaan yang terlalu lama berada dalam status processing.
    const recoverQuery = `
        UPDATE speech_assessments
        SET
            status = CASE
                WHEN attempt_count >= 3 THEN 'failed'
                ELSE 'queued'
            END,
            processing_error = COALESCE(
                processing_error,
                'worker processing lease expired'
            ),
            next_attempt_at = NOW(),
            processed_at = CASE
                WHEN attempt_count >= 3 THEN NOW()
                ELSE NULL
            END,
            updated_at = NOW()
        WHERE status = 'processing'
            AND updated_at < NOW() - INTERVAL '5 minutes'
    `

    if _, err := r.db.Exec(ctx, recoverQuery); err != nil {
        return nil, fmt.Errorf("recover stale assessments: %w", err)
    }

    // Mengambil satu antrean yang sudah siap diproses.
    const claimQuery = `
        WITH candidate AS (
            SELECT id
            FROM speech_assessments
            WHERE status = 'queued'
                AND next_attempt_at <= NOW()
                AND attempt_count < 3
            ORDER BY submitted_at ASC
            FOR UPDATE SKIP LOCKED
            LIMIT 1
        )
        UPDATE speech_assessments AS assessment
        SET
            status = 'processing',
            attempt_count = assessment.attempt_count + 1,
            processing_error = NULL,
            updated_at = NOW()
        FROM candidate
        WHERE assessment.id = candidate.id
        RETURNING
            assessment.id,
            assessment.practice_session_id,
            assessment.exercise_id,
            assessment.audio_key,
            assessment.status,
            assessment.recognized_text,
            assessment.pronunciation_score,
            assessment.feedback,
            assessment.processing_error,
            assessment.submitted_at,
            assessment.processed_at,
            assessment.created_at,
            assessment.updated_at
    `

    assessment, err := scanAssessment(
        r.db.QueryRow(ctx, claimQuery),
    )

    if errors.Is(err, pgx.ErrNoRows) {
        return nil, nil
    }

    if err != nil {
        return nil, fmt.Errorf("claim next queued assessment: %w", err)
    }

    return assessment, nil
}

// Retry menjadwalkan ulang assessment yang gagal diproses.
func (r *AssessmentRepository) Retry(
    ctx context.Context,
    id string,
    message string,
) (*model.SpeechAssessment, error) {
    const query = `
        UPDATE speech_assessments
        SET
            status = CASE
                WHEN attempt_count >= 3 THEN 'failed'
                ELSE 'queued'
            END,
            processing_error = $2,
            next_attempt_at = CASE
                WHEN attempt_count = 1 THEN NOW() + INTERVAL '5 seconds'
                WHEN attempt_count = 2 THEN NOW() + INTERVAL '15 seconds'
                ELSE NOW() + INTERVAL '30 seconds'
            END,
            processed_at = CASE
                WHEN attempt_count >= 3 THEN NOW()
                ELSE NULL
            END,
            updated_at = NOW()
        WHERE id = $1
            AND status = 'processing'
        RETURNING
            id,
            practice_session_id,
            exercise_id,
            audio_key,
            status,
            recognized_text,
            pronunciation_score,
            feedback,
            processing_error,
            submitted_at,
            processed_at,
            created_at,
            updated_at
    `

    assessment, err := scanAssessment(
        r.db.QueryRow(ctx, query, id, message),
    )
    if !errors.Is(err, pgx.ErrNoRows) {
        return assessment, err
    }

    _, lookupErr := r.GetByID(ctx, id)
    if lookupErr != nil {
        return nil, lookupErr
    }

    return nil, model.ErrInvalidStatus
}

// ValidatePracticeSession memastikan sesi, exercise, dan pemiliknya cocok.
func (r *AssessmentRepository) ValidatePracticeSession(
    ctx context.Context,
    sessionID string,
    exerciseID string,
    userID string,
) (bool, error) {
    const query = `
        SELECT EXISTS (
            SELECT 1
            FROM practice_sessions
            WHERE id = $1
                AND exercise_id = $2
                AND user_id = $3
        )
    `

    var valid bool

    err := r.db.QueryRow(
        ctx,
        query,
        sessionID,
        exerciseID,
        userID,
    ).Scan(&valid)

    if err != nil {
        return false, fmt.Errorf("validate practice session ownership: %w", err)
    }

    return valid, nil
}