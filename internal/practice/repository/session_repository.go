package repository

import (
    "context"

    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/practice/model"
)

// SessionRepository mendefinisikan operasi penyimpanan sesi latihan.
type SessionRepository interface {
    Create(ctx context.Context, userID *string, exerciseID string) (*model.PracticeSession, error)
    GetByID(ctx context.Context, id string) (*model.PracticeSession, error)
    ListByUser(ctx context.Context, userID string, limit int, offset int) ([]model.PracticeSession, error)
    Complete(ctx context.Context, id string) (*model.PracticeSession, error)
}