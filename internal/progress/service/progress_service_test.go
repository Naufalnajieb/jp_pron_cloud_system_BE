package service

import (
	"context"
	"errors"
	"testing"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/progress/model"
)

type fakeProgressRepository struct {
	summaryResult *model.ProgressSummary
	historyResult []model.ScoreHistoryItem

	lastUserID string
	lastLimit  int
	lastOffset int

	summaryCalled bool
	historyCalled bool
}

func (f *fakeProgressRepository) GetSummary(
	_ context.Context,
	userID string,
) (*model.ProgressSummary, error) {
	f.summaryCalled = true
	f.lastUserID = userID

	return f.summaryResult, nil
}

func (f *fakeProgressRepository) ListScoreHistory(
	_ context.Context,
	userID string,
	limit int,
	offset int,
) ([]model.ScoreHistoryItem, error) {
	f.historyCalled = true
	f.lastUserID = userID
	f.lastLimit = limit
	f.lastOffset = offset

	return f.historyResult, nil
}

// TestGetSummaryReturnsSummary memastikan ringkasan progres berhasil diambil.
func TestGetSummaryReturnsSummary(t *testing.T) {
	expected := &model.ProgressSummary{
		UserID:            "user-001",
		TotalSessions:     5,
		CompletedSessions: 3,
	}

	repo := &fakeProgressRepository{
		summaryResult: expected,
	}

	progressService := NewProgressService(repo)

	result, err := progressService.GetSummary(
		context.Background(),
		" user-001 ",
	)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.TotalSessions != expected.TotalSessions {
		t.Errorf(
			"expected %d sessions, got %d",
			expected.TotalSessions,
			result.TotalSessions,
		)
	}

	if repo.lastUserID != "user-001" {
		t.Errorf("expected trimmed user ID, got %q", repo.lastUserID)
	}
}

// TestGetSummaryRejectsEmptyUserID memastikan user ID kosong ditolak.
func TestGetSummaryRejectsEmptyUserID(t *testing.T) {
	repo := &fakeProgressRepository{}
	progressService := NewProgressService(repo)

	_, err := progressService.GetSummary(
		context.Background(),
		"   ",
	)

	if !errors.Is(err, model.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}

	if repo.summaryCalled {
		t.Error("repository should not be called")
	}
}

// TestListScoreHistoryUsesDefaultPagination memastikan pagination default digunakan.
func TestListScoreHistoryUsesDefaultPagination(t *testing.T) {
	repo := &fakeProgressRepository{
		historyResult: []model.ScoreHistoryItem{},
	}

	progressService := NewProgressService(repo)

	result, err := progressService.ListScoreHistory(
		context.Background(),
		"user-001",
		0,
		0,
	)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.Limit != 20 {
		t.Errorf("expected default limit 20, got %d", result.Limit)
	}

	if result.Offset != 0 {
		t.Errorf("expected offset 0, got %d", result.Offset)
	}

	if repo.lastLimit != 20 {
		t.Errorf("expected repository limit 20, got %d", repo.lastLimit)
	}
}

// TestListScoreHistoryRejectsInvalidInput memastikan input pagination tidak valid ditolak.
func TestListScoreHistoryRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name   string
		userID string
		limit  int
		offset int
	}{
		{
			name:   "empty user ID",
			userID: "",
			limit:  20,
			offset: 0,
		},
		{
			name:   "limit exceeds maximum",
			userID: "user-001",
			limit:  51,
			offset: 0,
		},
		{
			name:   "negative limit",
			userID: "user-001",
			limit:  -1,
			offset: 0,
		},
		{
			name:   "negative offset",
			userID: "user-001",
			limit:  20,
			offset: -1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := &fakeProgressRepository{}
			progressService := NewProgressService(repo)

			_, err := progressService.ListScoreHistory(
				context.Background(),
				test.userID,
				test.limit,
				test.offset,
			)

			if !errors.Is(err, model.ErrInvalidInput) {
				t.Errorf("expected ErrInvalidInput, got %v", err)
			}

			if repo.historyCalled {
				t.Error("repository should not be called")
			}
		})
	}
}
