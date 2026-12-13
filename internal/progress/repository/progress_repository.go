package repository

import (
	"context"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/progress/model"
)

// ProgressRepository mendefinisikan operasi pembacaan data progres pengguna.
type ProgressRepository interface {
	GetSummary(ctx context.Context, userID string) (*model.ProgressSummary, error)
	ListScoreHistory(ctx context.Context, userID string, limit int, offset int) ([]model.ScoreHistoryItem, error)
}
