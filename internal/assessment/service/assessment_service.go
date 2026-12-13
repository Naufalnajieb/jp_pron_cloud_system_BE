package service

import (
    "context"
    "encoding/json"
    "regexp"
    "strings"

    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/model"
    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/repository"
)

// AssessmentService menjalankan aturan bisnis penilaian pelafalan.
type AssessmentService struct {
    repository repository.AssessmentRepository
}

// NewAssessmentService membuat service dengan repository yang digunakan.
func NewAssessmentService(repo repository.AssessmentRepository) *AssessmentService {
    return &AssessmentService{
        repository: repo,
    }
}

// uuidPattern memeriksa format UUID standar.
var uuidPattern = regexp.MustCompile(
    `^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`,
)

// validateUUID memeriksa ID sebelum diteruskan ke repository.
func validateUUID(id string) bool {
    return uuidPattern.MatchString(strings.TrimSpace(id))
}

// Create membuat permintaan penilaian pelafalan baru.
func (s *AssessmentService) Create(
    ctx context.Context,
    input model.CreateAssessmentInput,
) (*model.SpeechAssessment, error) {
    input.PracticeSessionID = strings.TrimSpace(input.PracticeSessionID)
    input.ExerciseID = strings.TrimSpace(input.ExerciseID)
    input.AudioKey = strings.TrimSpace(input.AudioKey)

    if !validateUUID(input.PracticeSessionID) {
        return nil, model.ErrInvalidInput
    }

    if !validateUUID(input.ExerciseID) {
        return nil, model.ErrInvalidInput
    }

    // Audio key harus berupa object key, bukan URL publik atau presigned URL.
    if input.AudioKey == "" ||
        len(input.AudioKey) > 1024 ||
        strings.Contains(input.AudioKey, "://") {
        return nil, model.ErrInvalidInput
    }

    return s.repository.Create(ctx, input)
}

// GetByID mengambil hasil atau status penilaian berdasarkan ID.
func (s *AssessmentService) GetByID(
    ctx context.Context,
    id string,
) (*model.SpeechAssessment, error) {
    if !validateUUID(id) {
        return nil, model.ErrInvalidInput
    }

    return s.repository.GetByID(ctx, id)
}

// MarkProcessing menandai bahwa worker mulai memproses audio.
func (s *AssessmentService) MarkProcessing(
    ctx context.Context,
    id string,
) (*model.SpeechAssessment, error) {
    if !validateUUID(id) {
        return nil, model.ErrInvalidInput
    }

    return s.repository.MarkProcessing(ctx, id)
}

// Complete menyimpan hasil analisis dari speech worker.
func (s *AssessmentService) Complete(
    ctx context.Context,
    id string,
    result model.AssessmentResult,
) (*model.SpeechAssessment, error) {
    if !validateUUID(id) {
        return nil, model.ErrInvalidInput
    }

    if result.PronunciationScore < 0 || result.PronunciationScore > 100 {
        return nil, model.ErrInvalidInput
    }

    if len(result.Feedback) == 0 || !json.Valid(result.Feedback) {
        return nil, model.ErrInvalidInput
    }

    return s.repository.Complete(ctx, id, result)
}

// Fail mencatat pesan kegagalan pemrosesan audio.
func (s *AssessmentService) Fail(
    ctx context.Context,
    id string,
    message string,
) (*model.SpeechAssessment, error) {
    if !validateUUID(id) {
        return nil, model.ErrInvalidInput
    }

    message = strings.TrimSpace(message)
    if message == "" || len(message) > 2000 {
        return nil, model.ErrInvalidInput
    }

    return s.repository.Fail(ctx, id, message)
}

// ValidatePracticeSession memeriksa kepemilikan sesi sebelum assessment dibuat.
func (s *AssessmentService) ValidatePracticeSession(
    ctx context.Context,
    sessionID string,
    exerciseID string,
    userID string,
) (bool, error) {
    if !validateUUID(sessionID) || !validateUUID(exerciseID) {
        return false, model.ErrInvalidInput
    }

    userID = strings.TrimSpace(userID)
    if userID == "" || len(userID) > 255 {
        return false, model.ErrInvalidInput
    }

    return s.repository.ValidatePracticeSession(
        ctx,
        sessionID,
        exerciseID,
        userID,
    )
}