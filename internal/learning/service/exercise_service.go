package service

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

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
	return &ExerciseService{repository: repo}
}

func (s *ExerciseService) List(
	ctx context.Context,
	filter model.ExerciseFilter,
) ([]model.Exercise, int, error) {
	if filter.Limit == 0 {
		filter.Limit = 20
	}

	if filter.Limit < 1 ||
		filter.Limit > 50 ||
		filter.Offset < 0 {
		return nil, 0, ErrInvalidFilter
	}

	filter.Search = strings.TrimSpace(filter.Search)

	if utf8.RuneCountInString(filter.Search) > 120 {
		return nil, 0, ErrInvalidFilter
	}

	return s.repository.List(ctx, filter)
}

func (s *ExerciseService) GetByID(
	ctx context.Context,
	id string,
) (model.Exercise, error) {
	if strings.TrimSpace(id) == "" {
		return model.Exercise{}, ErrInvalidFilter
	}

	return s.repository.GetByID(ctx, id)
}

func (s *ExerciseService) GetRandom(
	ctx context.Context,
) (model.Exercise, error) {
	return s.repository.GetRandom(ctx)
}