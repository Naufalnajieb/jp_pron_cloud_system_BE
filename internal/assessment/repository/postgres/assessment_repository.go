package postgres

import (
    "context"
    "encoding/json"
    "errors"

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
            recognized_text = $2,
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