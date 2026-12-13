package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
    
    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/platform/auth"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/practice/model"
)

// SessionUseCase mendefinisikan operasi service yang dibutuhkan handler.
type SessionUseCase interface {
	Create(ctx context.Context, userID *string, input model.CreateSessionInput) (*model.PracticeSession, error)
	GetByID(ctx context.Context, id string) (*model.PracticeSession, error)
	Complete(ctx context.Context, id string) (*model.PracticeSession, error)
}

// SessionHandler menangani HTTP request untuk sesi latihan.
type SessionHandler struct {
	service SessionUseCase
}

// NewSessionHandler membuat handler dengan service yang digunakan.
func NewSessionHandler(sessionService SessionUseCase) *SessionHandler {
	return &SessionHandler{
		service: sessionService,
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
		writeError(w, http.StatusNotFound, "practice session not found")

	case errors.Is(err, model.ErrInvalidStatus):
		writeError(w, http.StatusConflict, "practice session cannot be completed")

	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

// Create membuat sesi latihan baru dari exercise yang dipilih.
func (h *SessionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input model.CreateSessionInput

	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request body")
		return
	}

	// Mengambil identitas pengguna dari token jika autentikasi aktif.
    userID := input.UserID
    if principal, ok := auth.PrincipalFromContext(r.Context()); ok {
        userID = &principal.Subject
    }

    session, err := h.service.Create(r.Context(), userID, input)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, session)
}

// GetByID mengambil detail satu sesi latihan.
func (h *SessionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("id")

	session, err := h.service.GetByID(r.Context(), sessionID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

    if principal, ok := auth.PrincipalFromContext(r.Context()); ok {
        if !isSessionOwnedBy(session, principal) {
            writeError(w, http.StatusNotFound, "practice session not found")
            return
        }
    }

	writeJSON(w, http.StatusOK, session)
}

// Complete menyelesaikan sesi latihan yang sedang berjalan.
func (h *SessionHandler) Complete(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("id")

	existingSession, err := h.service.GetByID(r.Context(), sessionID)
    if err != nil {
        handleServiceError(w, err)
        return
    }

    if principal, ok := auth.PrincipalFromContext(r.Context()); ok {
        if !isSessionOwnedBy(existingSession, principal) {
            writeError(w, http.StatusNotFound, "practice session not found")
            return
        }
    }

    session, err := h.service.Complete(r.Context(), sessionID)
    if err != nil {
        handleServiceError(w, err)
        return
    }

	writeJSON(w, http.StatusOK, session)
}

// isSessionOwnedBy memastikan sesi merupakan milik pengguna yang terautentikasi.
func isSessionOwnedBy(session *model.PracticeSession, principal auth.Principal) bool {
    return session.UserID != nil && *session.UserID == principal.Subject
}