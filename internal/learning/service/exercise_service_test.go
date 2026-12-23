package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/learning/model"
)

type fakeExerciseRepository struct {
	exercises  []model.Exercise
	total      int
	lastFilter model.ExerciseFilter
	randomErr  error
}

func (r *fakeExerciseRepository) List(
	_ context.Context,
	filter model.ExerciseFilter,
) ([]model.Exercise, int, error) {
	r.lastFilter = filter

	total := r.total
	if total == 0 {
		total = len(r.exercises)
	}

	return r.exercises, total, nil
}

func (r *fakeExerciseRepository) GetByID(
	_ context.Context,
	id string,
) (model.Exercise, error) {
	for _, exercise := range r.exercises {
		if exercise.ID == id {
			return exercise, nil
		}
	}

	return model.Exercise{}, model.ErrNotFound
}

func (r *fakeExerciseRepository) GetRandom(
	_ context.Context,
) (model.Exercise, error) {
	if r.randomErr != nil {
		return model.Exercise{}, r.randomErr
	}

	if len(r.exercises) == 0 {
		return model.Exercise{}, model.ErrNotFound
	}

	return r.exercises[0], nil
}

func TestListUsesDefaultLimit(t *testing.T) {
	repo := &fakeExerciseRepository{}
	svc := NewExerciseService(repo)

	_, _, err := svc.List(
		context.Background(),
		model.ExerciseFilter{},
	)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if repo.lastFilter.Limit != 20 {
		t.Errorf(
			"limit = %d, want 20",
			repo.lastFilter.Limit,
		)
	}
}

func TestListAcceptsValidFilter(t *testing.T) {
	repo := &fakeExerciseRepository{
		exercises: []model.Exercise{
			{
				ID:         "exercise-001",
				SentenceJA: "私は学生です。",
			},
		},
		total: 1,
	}
	svc := NewExerciseService(repo)

	exercises, total, err := svc.List(
		context.Background(),
		model.ExerciseFilter{
			Search: "  私は  ",
			UserID: "cognito-user-001",
			Limit:  20,
			Offset: 20,
		},
	)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(exercises) != 1 {
		t.Fatalf("exercise count = %d, want 1", len(exercises))
	}

	if total != 1 {
		t.Fatalf("total = %d, want 1", total)
	}

	if repo.lastFilter.Search != "私は" {
		t.Errorf(
			"search = %q, want %q",
			repo.lastFilter.Search,
			"私は",
		)
	}

	if repo.lastFilter.UserID != "cognito-user-001" {
		t.Errorf(
			"user ID = %q, want cognito-user-001",
			repo.lastFilter.UserID,
		)
	}

	if repo.lastFilter.Offset != 20 {
		t.Errorf(
			"offset = %d, want 20",
			repo.lastFilter.Offset,
		)
	}
}

func TestListRejectsInvalidLimit(t *testing.T) {
	repo := &fakeExerciseRepository{}
	svc := NewExerciseService(repo)

	_, _, err := svc.List(
		context.Background(),
		model.ExerciseFilter{
			Limit: 100,
		},
	)

	if !errors.Is(err, ErrInvalidFilter) {
		t.Fatalf(
			"error = %v, want ErrInvalidFilter",
			err,
		)
	}
}

func TestListRejectsNegativeOffset(t *testing.T) {
	repo := &fakeExerciseRepository{}
	svc := NewExerciseService(repo)

	_, _, err := svc.List(
		context.Background(),
		model.ExerciseFilter{
			Limit:  20,
			Offset: -1,
		},
	)

	if !errors.Is(err, ErrInvalidFilter) {
		t.Fatalf(
			"error = %v, want ErrInvalidFilter",
			err,
		)
	}
}

func TestListRejectsLongSearch(t *testing.T) {
	repo := &fakeExerciseRepository{}
	svc := NewExerciseService(repo)

	_, _, err := svc.List(
		context.Background(),
		model.ExerciseFilter{
			Search: strings.Repeat("日", 121),
			Limit:  20,
		},
	)

	if !errors.Is(err, ErrInvalidFilter) {
		t.Fatalf(
			"error = %v, want ErrInvalidFilter",
			err,
		)
	}
}

func TestGetRandomReturnsExercise(t *testing.T) {
	repo := &fakeExerciseRepository{
		exercises: []model.Exercise{
			{
				ID:         "exercise-001",
				SentenceJA: "私は学生です。",
			},
		},
	}
	svc := NewExerciseService(repo)

	result, err := svc.GetRandom(context.Background())
	if err != nil {
		t.Fatalf("GetRandom() error = %v", err)
	}

	if result.ID != "exercise-001" {
		t.Errorf(
			"exercise ID = %q, want exercise-001",
			result.ID,
		)
	}
}

func TestGetRandomReturnsNotFoundWhenEmpty(t *testing.T) {
	repo := &fakeExerciseRepository{}
	svc := NewExerciseService(repo)

	_, err := svc.GetRandom(context.Background())

	if !errors.Is(err, model.ErrNotFound) {
		t.Fatalf(
			"error = %v, want ErrNotFound",
			err,
		)
	}
}