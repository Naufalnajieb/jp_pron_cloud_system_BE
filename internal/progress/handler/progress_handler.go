package handler

import (
    "context"
    "encoding/json"
    "errors"
    "net/http"
    "strconv"

    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/platform/auth"
    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/progress/model"
)

// ProgressUseCase mendefinisikan operasi service yang dibutuhkan handler.
type ProgressUseCase interface {
    GetSummary(
        ctx context.Context,
        userID string,
    ) (*model.ProgressSummary, error)

    ListScoreHistory(
        ctx context.Context,
        userID string,
        limit int,
        offset int,
    ) (*model.ScoreHistoryPage, error)
}

// ProgressHandler menangani HTTP request untuk progres pengguna.
type ProgressHandler struct {
    service ProgressUseCase
}

// NewProgressHandler membuat handler dengan service yang digunakan.
func NewProgressHandler(progressService ProgressUseCase) *ProgressHandler {
    return &ProgressHandler{
        service: progressService,
    }
}

// writeJSON mengirimkan response dalam format JSON.
func writeJSON(w http.ResponseWriter, statusCode int, data any) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(statusCode)

    _ = json.NewEncoder(w).Encode(data)
}

// writeError mengirimkan response error yang konsisten.
func writeError(w http.ResponseWriter, statusCode int, message string) {
    writeJSON(w, statusCode, map[string]string{
        "error": message,
    })
}

// handleServiceError menerjemahkan error service menjadi HTTP status.
func handleServiceError(w http.ResponseWriter, err error) {
    switch {
    case errors.Is(err, model.ErrInvalidInput):
        writeError(w, http.StatusBadRequest, "invalid request input")

    default:
        writeError(w, http.StatusInternalServerError, "internal server error")
    }
}

// authorizedUserID memastikan pengguna hanya membaca progres miliknya.
func authorizedUserID(w http.ResponseWriter, r *http.Request) (string, bool) {
    requestedUserID := r.PathValue("user_id")

    principal, authenticated := auth.PrincipalFromContext(r.Context())
    if !authenticated {
        return requestedUserID, true
    }

    if requestedUserID != "me" && requestedUserID != principal.Subject {
        writeError(w, http.StatusNotFound, "progress not found")
        return "", false
    }

    return principal.Subject, true
}

// GetSummary mengambil ringkasan progres pengguna.
func (h *ProgressHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
    userID, ok := authorizedUserID(w, r)
    if !ok {
        return
    }

    summary, err := h.service.GetSummary(r.Context(), userID)
    if err != nil {
        handleServiceError(w, err)
        return
    }

    writeJSON(w, http.StatusOK, summary)
}

// ListScoreHistory mengambil riwayat skor dengan pagination.
func (h *ProgressHandler) ListScoreHistory(
    w http.ResponseWriter,
    r *http.Request,
) {
    userID, ok := authorizedUserID(w, r)
    if !ok {
        return
    }

    limit := 0
    offset := 0

    if value := r.URL.Query().Get("limit"); value != "" {
        parsed, err := strconv.Atoi(value)
        if err != nil {
            writeError(w, http.StatusBadRequest, "invalid limit")
            return
        }

        limit = parsed
    }

    if value := r.URL.Query().Get("offset"); value != "" {
        parsed, err := strconv.Atoi(value)
        if err != nil {
            writeError(w, http.StatusBadRequest, "invalid offset")
            return
        }

        offset = parsed
    }

    history, err := h.service.ListScoreHistory(
        r.Context(),
        userID,
        limit,
        offset,
    )
    if err != nil {
        handleServiceError(w, err)
        return
    }

    writeJSON(w, http.StatusOK, history)
}