package repository

import (
    "context"

    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/model"
)

// AssessmentRepository mendefinisikan operasi penyimpanan assessment.
type AssessmentRepository interface {
    Create(
        ctx context.Context,
        input model.CreateAssessmentInput,
    ) (*model.SpeechAssessment, error)

    GetByID(
        ctx context.Context,
        id string,
    ) (*model.SpeechAssessment, error)

    MarkProcessing(
        ctx context.Context,
        id string,
    ) (*model.SpeechAssessment, error)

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

    ValidatePracticeSession(
        ctx context.Context,
        sessionID string,
        exerciseID string,
        userID string,
    ) (bool, error)
}