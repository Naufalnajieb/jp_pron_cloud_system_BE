package model

import (
    "encoding/json"
    "time"
)

// AssessmentStatus menentukan kondisi pemrosesan penilaian pelafalan.
type AssessmentStatus string

const (
    StatusQueued AssessmentStatus = "queued"
    StatusProcessing AssessmentStatus = "processing"
    StatusCompleted AssessmentStatus = "completed"
    StatusFailed AssessmentStatus = "failed"
)

// SpeechAssessment merepresentasikan satu permintaan penilaian pelafalan.
type SpeechAssessment struct {
    ID string `json:"id"`
    PracticeSessionID string `json:"practice_session_id"`
    ExerciseID string `json:"exercise_id"`
    AudioKey string `json:"audio_key"`
    Status AssessmentStatus `json:"status"`
    RecognizedText *string `json:"recognized_text,omitempty"`
    PronunciationScore *float64 `json:"pronunciation_score,omitempty"`
    Feedback json.RawMessage `json:"feedback,omitempty"`
    ProcessingError *string `json:"processing_error,omitempty"`
    SubmittedAt time.Time `json:"submitted_at"`
    ProcessedAt *time.Time `json:"processed_at,omitempty"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

// CreateAssessmentInput berisi data yang dibutuhkan untuk mengajukan penilaian.
type CreateAssessmentInput struct {
    PracticeSessionID string `json:"practice_session_id"`
    ExerciseID string `json:"exercise_id"`
    AudioKey string `json:"audio_key"`
}

// AssessmentResult berisi hasil analisis dari Speech Worker.
type AssessmentResult struct {
    RecognizedText string `json:"recognized_text"`
    PronunciationScore float64 `json:"pronunciation_score"`
    Feedback json.RawMessage `json:"feedback"`
}