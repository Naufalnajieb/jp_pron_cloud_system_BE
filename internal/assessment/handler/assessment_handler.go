package handler

import (
    "context"
    "encoding/json"
    "errors"
    "io"
    "net/http"

    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/model"
)

// AssessmentUseCase mendefinisikan operasi service yang dibutuhkan handler.
type AssessmentUseCase interface {
    Create(ctx context.Context, input model.CreateAssessmentInput) (*model.SpeechAssessment, error)
    GetByID(ctx context.Context, id string) (*model.SpeechAssessment, error)
}

// AssessmentHandler menangani HTTP request untuk penilaian pelafalan.
type AssessmentHandler struct {
    service AssessmentUseCase
}

// NewAssessmentHandler membuat handler dengan service yang digunakan.
func NewAssessmentHandler(assessmentService AssessmentUseCase) *AssessmentHandler {
    return &AssessmentHandler{
        service: assessmentService,
    }
}

// writeJSON mengirimkan HTTP response dalam format JSON.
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

// decodeJSON membaca request body dan menolak field yang tidak dikenal.
func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) error {
    r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

    decoder := json.NewDecoder(r.Body)
    decoder.DisallowUnknownFields()

    if err := decoder.Decode(destination); err != nil {
        return err
    }

    if err := decoder.Decode(&struct{}{}); err != io.EOF {
        return errors.New("request body must contain one JSON object")
    }

    return nil
}

// handleServiceError menerjemahkan error service menjadi HTTP status.
func handleServiceError(w http.ResponseWriter, err error) {
    switch {
    case errors.Is(err, model.ErrInvalidInput):
        writeError(w, http.StatusBadRequest, "invalid request input")

    case errors.Is(err, model.ErrNotFound):
        writeError(w, http.StatusNotFound, "speech assessment not found")

    case errors.Is(err, model.ErrInvalidStatus):
        writeError(w, http.StatusConflict, "speech assessment status conflict")

    default:
        writeError(w, http.StatusInternalServerError, "internal server error")
    }
}

// Create menerima permintaan penilaian audio baru.
func (h *AssessmentHandler) Create(w http.ResponseWriter, r *http.Request) {
    var input model.CreateAssessmentInput

    if err := decodeJSON(w, r, &input); err != nil {
        writeError(w, http.StatusBadRequest, "invalid JSON request body")
        return
    }

    assessment, err := h.service.Create(r.Context(), input)
    if err != nil {
        handleServiceError(w, err)
        return
    }

    // HTTP 202 menandakan permintaan diterima dan menunggu pemrosesan worker.
    writeJSON(w, http.StatusAccepted, assessment)
}

// GetByID mengambil status atau hasil penilaian berdasarkan ID.
func (h *AssessmentHandler) GetByID(w http.ResponseWriter, r *http.Request) {
    assessmentID := r.PathValue("id")

    assessment, err := h.service.GetByID(r.Context(), assessmentID)
    if err != nil {
        handleServiceError(w, err)
        return
    }

    writeJSON(w, http.StatusOK, assessment)
}