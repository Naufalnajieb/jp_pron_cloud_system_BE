package routes

import (
    "net/http"

    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/learning/handler"
)

func RegisterRoutes(
    mux *http.ServeMux,
    exerciseHandler *handler.ExerciseHandler,
) {
    mux.HandleFunc(
        "GET /api/v1/exercises",
        exerciseHandler.List,
    )

    mux.HandleFunc(
        "GET /api/v1/exercises/random",
        exerciseHandler.Random,
    )

    mux.HandleFunc(
        "GET /api/v1/exercises/{id}",
        exerciseHandler.GetByID,
    )
}