package service

import (
	"context"
	"strings"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/progress/model"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/progress/repository"
)

// ProgressService menjalankan aturan bisnis pembacaan progres pengguna.
type ProgressService struct {
	repository repository.ProgressRepository
}

// NewProgressService membuat service dengan repository yang digunakan.
func NewProgressService(repo repository.ProgressRepository) *ProgressService {
	return &ProgressService{
		repository: repo,
	}
}

// validateUserID memeriksa ID pengguna sebelum diteruskan ke repository.
func validateUserID(userID string) (string, error) {
	userID = strings.TrimSpace(userID)

	if userID == "" || len(userID) > 255 {
		return "", model.ErrInvalidInput
	}

	return userID, nil
}

// GetSummary mengambil ringkasan progres seorang pengguna.
func (s *ProgressService) GetSummary(
	ctx context.Context,
	userID string,
) (*model.ProgressSummary, error) {
	validUserID, err := validateUserID(userID)
	if err != nil {
		return nil, err
	}

	return s.repository.GetSummary(ctx, validUserID)
}

// ListScoreHistory mengambil riwayat skor pelafalan dengan pagination.
func (s *ProgressService) ListScoreHistory(
	ctx context.Context,
	userID string,
	limit int,
	offset int,
) (*model.ScoreHistoryPage, error) {
	validUserID, err := validateUserID(userID)
	if err != nil {
		return nil, err
	}

	if limit == 0 {
		limit = 20
	}

	if limit < 1 || limit > 50 || offset < 0 {
		return nil, model.ErrInvalidInput
	}

	items, err := s.repository.ListScoreHistory(
		ctx,
		validUserID,
		limit,
		offset,
	)
	if err != nil {
		return nil, err
	}

	return &model.ScoreHistoryPage{
		Items:  items,
		Limit:  limit,
		Offset: offset,
	}, nil
}
