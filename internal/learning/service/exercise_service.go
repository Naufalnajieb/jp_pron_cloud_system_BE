package service

import (
    "context"
    "errors"

    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/learning/model"
    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/learning/repository"
)

var ErrInvalidFilter = errors.New("invalid exercise filter")

type ExerciseService struct {
    repository repository.ExerciseRepository
}

func NewExerciseService(
    repo repository.ExerciseRepository,
) *ExerciseService {
    return &ExerciseService{
        repository: repo,
    }
}

func (s *ExerciseService) List(
    ctx context.Context,
    filter model.ExerciseFilter,
) ([]model.Exercise, error) {

    if filter.Limit == 0 {
        filter.Limit = 20
    }

    if filter.Limit < 1 || filter.Limit > 50 {
        return nil, ErrInvalidFilter
    }

    if filter.Offset < 0 {
        return nil, ErrInvalidFilter
    }

    return s.repository.List(ctx, filter)
}

func (s *ExerciseService) GetByID(
    ctx context.Context,
    id string,
) (model.Exercise, error) {

    if id == "" {
        return model.Exercise{}, ErrInvalidFilter
    }

    return s.repository.GetByID(ctx, id)
}

func (s *ExerciseService) GetRandom(
    ctx context.Context,
    level string,
    topic string,
) (model.Exercise, error) {

    return s.repository.GetRandom(ctx, level, topic)
}