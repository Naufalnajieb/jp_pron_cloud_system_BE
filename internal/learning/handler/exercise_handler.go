package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/learning/model"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/learning/service"
)

type ExerciseHandler struct {
	service *service.ExerciseService
}

// NewExerciseHandler membuat handler materi pembelajaran.
func NewExerciseHandler(svc *service.ExerciseService) *ExerciseHandler {
	return &ExerciseHandler{
		service: svc,
	}
}

// writeJSON mengirim respons JSON.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// writeError mengirim pesan error yang aman untuk client.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{
			"message": message,
		},
	})
}

// parsePositiveInt memvalidasi parameter integer positif.
func parsePositiveInt(value string, defaultValue int) (int, error) {
	if value == "" {
		return defaultValue, nil
	}

	number, err := strconv.Atoi(value)
	if err != nil || number < 1 {
		return 0, errors.New("invalid positive integer")
	}

	return number, nil
}

// List mengambil daftar materi beserta filter dan pagination.
func (h *ExerciseHandler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	page, err := parsePositiveInt(query.Get("page"), 1)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid page parameter")
		return
	}

	pageSize, err := parsePositiveInt(query.Get("page_size"), 20)
	if err != nil || pageSize > 50 {
		writeError(w, http.StatusBadRequest, "Invalid page_size parameter")
		return
	}

	filter := model.ExerciseFilter{
		Level:  query.Get("level"),
		Topic:  query.Get("topic"),
		Limit:  pageSize,
		Offset: (page - 1) * pageSize,
	}

	exercises, err := h.service.List(r.Context(), filter)
	if err != nil {
		if errors.Is(err, service.ErrInvalidFilter) {
			writeError(w, http.StatusBadRequest, "Invalid filter")
			return
		}

		slog.Error(
			"failed to list exercises",
			"error", err,
			"page", page,
			"page_size", pageSize,
			"level", filter.Level,
			"topic", filter.Topic,
		)

		writeError(w, http.StatusInternalServerError, "Failed to get exercises")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": exercises,
		"meta": map[string]int{
			"page":      page,
			"page_size": pageSize,
		},
	})
}

// GetByID mengambil satu materi berdasarkan ID.
func (h *ExerciseHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	exercise, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Exercise not found")
			return
		}

		slog.Error(
			"failed to get exercise",
			"error", err,
			"exercise_id", id,
		)

		writeError(w, http.StatusInternalServerError, "Failed to get exercise")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": exercise,
	})
}

// Random mengambil satu materi secara acak.
func (h *ExerciseHandler) Random(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	exercise, err := h.service.GetRandom(
		r.Context(),
		query.Get("level"),
		query.Get("topic"),
	)

	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			writeError(w, http.StatusNotFound, "No matching exercise found")
			return
		}

		slog.Error(
			"failed to get random exercise",
			"error", err,
			"level", query.Get("level"),
			"topic", query.Get("topic"),
		)

		writeError(w, http.StatusInternalServerError, "Failed to get exercise")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": exercise,
	})
}