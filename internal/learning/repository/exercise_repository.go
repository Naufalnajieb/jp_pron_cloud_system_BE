package repository

import (
	"context"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/learning/model"
)

type ExerciseRepository interface {
	List(
		ctx context.Context,
		filter model.ExerciseFilter,
	) ([]model.Exercise, int, error)

	GetByID(
		ctx context.Context,
		id string,
	) (model.Exercise, error)

	GetRandom(
		ctx context.Context,
	) (model.Exercise, error)
}