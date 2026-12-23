package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/learning/model"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/learning/service"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/platform/auth"
)

type ExerciseHandler struct {
	service *service.ExerciseService
}

func NewExerciseHandler(
	svc *service.ExerciseService,
) *ExerciseHandler {
	return &ExerciseHandler{service: svc}
}

func writeJSON(
	w http.ResponseWriter,
	status int,
	data any,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(
	w http.ResponseWriter,
	status int,
	message string,
) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{
			"message": message,
		},
	})
}

func parsePositiveInt(
	value string,
	defaultValue int,
) (int, error) {
	if value == "" {
		return defaultValue, nil
	}

	number, err := strconv.Atoi(value)

	if err != nil || number < 1 {
		return 0, errors.New("invalid positive integer")
	}

	return number, nil
}

func (h *ExerciseHandler) List(
	w http.ResponseWriter,
	r *http.Request,
) {
	query := r.URL.Query()

	page, err := parsePositiveInt(query.Get("page"), 1)
	if err != nil || page > 1_000_000 {
		writeError(w, http.StatusBadRequest, "Invalid page parameter")
		return
	}

	pageSize, err := parsePositiveInt(query.Get("page_size"), 20)
	if err != nil || pageSize > 50 {
		writeError(w, http.StatusBadRequest, "Invalid page_size parameter")
		return
	}

	filter := model.ExerciseFilter{
		Search: strings.TrimSpace(query.Get("search")),
		Limit:  pageSize,
		Offset: (page - 1) * pageSize,
	}

	// Jika pengguna sudah login, urutan materi menjadi personal.
	if principal, ok := auth.PrincipalFromContext(r.Context()); ok {
		filter.UserID = principal.Subject
	}

	exercises, total, err := h.service.List(r.Context(), filter)

	if err != nil {
		if errors.Is(err, service.ErrInvalidFilter) {
			writeError(
				w,
				http.StatusBadRequest,
				"Invalid pagination or search parameters",
			)
			return
		}

		slog.Error(
			"failed to list exercises",
			"error", err,
			"page", page,
			"page_size", pageSize,
		)

		writeError(
			w,
			http.StatusInternalServerError,
			"Failed to get exercises",
		)
		return
	}

	totalPages := 0

	if total > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": exercises,
		"meta": map[string]int{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": totalPages,
		},
	})
}

func (h *ExerciseHandler) GetByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := r.PathValue("id")

	exercise, err := h.service.GetByID(r.Context(), id)

	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			writeError(
				w,
				http.StatusNotFound,
				"Exercise not found",
			)
			return
		}

		slog.Error(
			"failed to get exercise",
			"error", err,
			"exercise_id", id,
		)

		writeError(
			w,
			http.StatusInternalServerError,
			"Failed to get exercise",
		)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": exercise,
	})
}

func (h *ExerciseHandler) Random(
	w http.ResponseWriter,
	r *http.Request,
) {
	exercise, err := h.service.GetRandom(r.Context())

	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			writeError(
				w,
				http.StatusNotFound,
				"No exercise is available",
			)
			return
		}

		slog.Error(
			"failed to get random exercise",
			"error", err,
		)

		writeError(
			w,
			http.StatusInternalServerError,
			"Failed to get exercise",
		)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": exercise,
	})
}