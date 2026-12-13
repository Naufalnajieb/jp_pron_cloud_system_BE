package repository

import (
    "context"
    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/learning/model"
)

type ExerciseRepository interface {
    List(
        ctx context.Context,
        filter model.ExerciseFilter,
    ) ([]model.Exercise, error)

    GetByID(
        ctx context.Context,
        id string,
    ) (model.Exercise, error)

    GetRandom(
        ctx context.Context,
        level string,
        topic string,
    ) (model.Exercise, error)
}