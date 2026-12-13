package service

import (
	"context"
	"regexp"
	"strings"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/practice/model"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/practice/repository"
)

// SessionService menjalankan aturan bisnis untuk sesi latihan.
type SessionService struct {
	repository repository.SessionRepository
}

// NewSessionService membuat service dengan repository yang digunakan.
func NewSessionService(repo repository.SessionRepository) *SessionService {
	return &SessionService{
		repository: repo,
	}
}

// uuidPattern memastikan ID menggunakan format UUID standar.
var uuidPattern = regexp.MustCompile(
	`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`,
)

// validateUUID memeriksa format ID sebelum diteruskan ke database.
func validateUUID(id string) bool {
	return uuidPattern.MatchString(strings.TrimSpace(id))
}

// Create membuat sesi latihan baru berdasarkan ID exercise.
func (s *SessionService) Create(
	ctx context.Context,
	userID *string,
	input model.CreateSessionInput,
) (*model.PracticeSession, error) {
	exerciseID := strings.TrimSpace(input.ExerciseID)

	if !validateUUID(exerciseID) {
		return nil, model.ErrInvalidInput
	}

	if userID != nil {
		normalizedUserID := strings.TrimSpace(*userID)
		if normalizedUserID == "" || len(normalizedUserID) > 255 {
			return nil, model.ErrInvalidInput
		}
		userID = &normalizedUserID
	}

	return s.repository.Create(ctx, userID, exerciseID)
}

// GetByID mengambil detail sesi latihan berdasarkan ID.
func (s *SessionService) GetByID(
	ctx context.Context,
	id string,
) (*model.PracticeSession, error) {
	if !validateUUID(id) {
		return nil, model.ErrInvalidInput
	}

	return s.repository.GetByID(ctx, id)
}

// ListByUser mengambil riwayat sesi milik pengguna dengan pagination.
func (s *SessionService) ListByUser(
	ctx context.Context,
	userID string,
	limit int,
	offset int,
) ([]model.PracticeSession, error) {
	if strings.TrimSpace(userID) == "" || limit < 0 || offset < 0 {
		return nil, model.ErrInvalidInput
	}

	if limit == 0 {
		limit = 20
	}

	if limit > 50 {
		return nil, model.ErrInvalidInput
	}

	return s.repository.ListByUser(ctx, userID, limit, offset)
}

// Complete menyelesaikan sesi latihan yang masih berjalan.
func (s *SessionService) Complete(
	ctx context.Context,
	id string,
) (*model.PracticeSession, error) {
	if !validateUUID(id) {
		return nil, model.ErrInvalidInput
	}

	return s.repository.Complete(ctx, id)
}
