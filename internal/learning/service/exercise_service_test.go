package service

import (
    "context"
    "testing"

    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/learning/model"
)

// fakeExerciseRepository digunakan untuk menguji service tanpa database.
type fakeExerciseRepository struct {
    exercises []model.Exercise
    lastFilter model.ExerciseFilter
}

// List mengembalikan data latihan simulasi.
func (r *fakeExerciseRepository) List(
    ctx context.Context,
    filter model.ExerciseFilter,
) ([]model.Exercise, error) {
    r.lastFilter = filter
    return r.exercises, nil
}

// GetByID mencari latihan berdasarkan ID dari data simulasi.
func (r *fakeExerciseRepository) GetByID(
    ctx context.Context,
    id string,
) (model.Exercise, error) {
    for _, exercise := range r.exercises {
        if exercise.ID == id {
            return exercise, nil
        }
    }

    return model.Exercise{}, model.ErrNotFound
}

// GetRandom mengembalikan satu data latihan simulasi.
func (r *fakeExerciseRepository) GetRandom(
    ctx context.Context,
    level string,
    topic string,
) (model.Exercise, error) {
    if len(r.exercises) == 0 {
        return model.Exercise{}, model.ErrNotFound
    }

    return r.exercises[0], nil
}

// TestListUsesDefaultLimit memastikan service menggunakan limit default 20.
func TestListUsesDefaultLimit(t *testing.T) {
    repo := &fakeExerciseRepository{}
    svc := NewExerciseService(repo)

    _, err := svc.List(context.Background(), model.ExerciseFilter{})

    if err != nil {
        t.Fatalf("expected no error, got %v", err)
    }

    if repo.lastFilter.Limit != 20 {
        t.Errorf("expected limit 20, got %d", repo.lastFilter.Limit)
    }
}

// TestListRejectsInvalidLimit memastikan limit maksimal 50 diterapkan.
func TestListRejectsInvalidLimit(t *testing.T) {
    repo := &fakeExerciseRepository{}
    svc := NewExerciseService(repo)

    _, err := svc.List(context.Background(), model.ExerciseFilter{
        Limit: 100,
    })

    if err != ErrInvalidFilter {
        t.Errorf("expected ErrInvalidFilter, got %v", err)
    }
}

// TestGetRandomReturnsExercise memastikan service dapat mengambil latihan random.
func TestGetRandomReturnsExercise(t *testing.T) {
    repo := &fakeExerciseRepository{
        exercises: []model.Exercise{
            {
                ID: "exercise-001",
                SentenceJA: "私は学生です。",
                JLPTLevel: "N5",
            },
        },
    }

    svc := NewExerciseService(repo)

    result, err := svc.GetRandom(
        context.Background(),
        "N5",
        "",
    )

    if err != nil {
        t.Fatalf("expected no error, got %v", err)
    }

    if result.ID != "exercise-001" {
        t.Errorf("unexpected exercise ID: %s", result.ID)
    }
}