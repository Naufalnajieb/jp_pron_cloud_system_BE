package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/model"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/service"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/platform/auth"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/platform/storage"
)

// AssessmentHandler menangani upload audio dan hasil penilaian.
type AssessmentHandler struct {
	service      *service.AssessmentService
	audioStorage storage.AudioStorage
}

// NewAssessmentHandler membuat handler assessment.
func NewAssessmentHandler(
	svc *service.AssessmentService,
	audioStorage storage.AudioStorage,
) *AssessmentHandler {
	return &AssessmentHandler{
		service:      svc,
		audioStorage: audioStorage,
	}
}

// writeJSON mengirim respons JSON.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// writeError mengirim error dalam format konsisten.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{
			"message": message,
		},
	})
}

// resolveUserID mengutamakan identitas Cognito.
// Parameter form hanya digunakan saat pengembangan lokal.
func resolveUserID(r *http.Request, developmentUserID string) string {
	if principal, ok := auth.PrincipalFromContext(r.Context()); ok {
		return strings.TrimSpace(principal.Subject)
	}

	return strings.TrimSpace(developmentUserID)
}

// UploadAudio menerima rekaman dan memasukkannya ke antrean assessment.
func (h *AssessmentHandler) UploadAudio(
	w http.ResponseWriter,
	r *http.Request,
) {
	r.Body = http.MaxBytesReader(
		w,
		r.Body,
		storage.MaxAudioSize+(1<<20),
	)

	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			writeError(
				w,
				http.StatusRequestEntityTooLarge,
				"Audio upload exceeds the maximum request size",
			)
			return
		}

		writeError(
			w,
			http.StatusBadRequest,
			"Invalid multipart request",
		)
		return
	}

	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	sessionID := strings.TrimSpace(r.FormValue("practice_session_id"))
	exerciseID := strings.TrimSpace(r.FormValue("exercise_id"))
	userID := resolveUserID(r, r.FormValue("user_id"))

	if sessionID == "" || exerciseID == "" || userID == "" {
		writeError(
			w,
			http.StatusBadRequest,
			"Practice session, exercise, and user identity are required",
		)
		return
	}

	validSession, err := h.service.ValidatePracticeSession(
		r.Context(),
		sessionID,
		exerciseID,
		userID,
	)
	if err != nil {
		slog.Error(
			"failed to validate practice session",
			"error", err,
			"session_id", sessionID,
			"exercise_id", exerciseID,
		)

		writeError(
			w,
			http.StatusInternalServerError,
			"Failed to validate practice session",
		)
		return
	}

	if !validSession {
		writeError(
			w,
			http.StatusNotFound,
			"Practice session not found or does not belong to user",
		)
		return
	}

	audioFile, audioHeader, err := r.FormFile("audio")
	if err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"Audio file is required",
		)
		return
	}
	defer audioFile.Close()

	if audioHeader.Size > storage.MaxAudioSize {
		writeError(
			w,
			http.StatusRequestEntityTooLarge,
			"Audio file exceeds the 10 MB limit",
		)
		return
	}

	extension := strings.ToLower(
		filepath.Ext(filepath.Base(audioHeader.Filename)),
	)
	if extension == "" {
		writeError(
			w,
			http.StatusUnsupportedMediaType,
			"Audio file extension is required",
		)
		return
	}

	audioKey, err := h.audioStorage.Save(
		r.Context(),
		audioFile,
		extension,
	)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrAudioTooLarge):
			writeError(
				w,
				http.StatusRequestEntityTooLarge,
				"Audio file exceeds the 10 MB limit",
			)

		case errors.Is(err, storage.ErrInvalidExtension):
			writeError(
				w,
				http.StatusUnsupportedMediaType,
				"Audio format is not supported",
			)

		default:
			slog.Error("failed to store uploaded audio", "error", err)
			writeError(
				w,
				http.StatusInternalServerError,
				"Failed to store uploaded audio",
			)
		}
		return
	}

	assessment, err := h.service.Create(
		r.Context(),
		model.CreateAssessmentInput{
			PracticeSessionID: sessionID,
			ExerciseID:        exerciseID,
			AudioKey:          audioKey,
		},
	)
	if err != nil {
		if deleteErr := h.audioStorage.Delete(r.Context(), audioKey); deleteErr != nil {
			slog.Error(
				"failed to delete orphaned audio",
				"error", deleteErr,
				"audio_key", audioKey,
			)
		}

		slog.Error(
			"failed to create assessment",
			"error", err,
			"session_id", sessionID,
		)

		writeError(
			w,
			http.StatusInternalServerError,
			"Failed to create assessment",
		)
		return
	}

	writeJSON(w, http.StatusAccepted, assessment)
}

// GetByID mengambil status atau hasil assessment milik pengguna.
func (h *AssessmentHandler) GetByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	assessmentID := r.PathValue("id")

	assessment, err := h.service.GetByID(
		r.Context(),
		assessmentID,
	)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Assessment not found")
			return
		}

		slog.Error(
			"failed to get assessment",
			"error", err,
			"assessment_id", assessmentID,
		)

		writeError(
			w,
			http.StatusInternalServerError,
			"Failed to get assessment",
		)
		return
	}

	userID := resolveUserID(r, r.URL.Query().Get("user_id"))
	if userID == "" {
		writeError(
			w,
			http.StatusUnauthorized,
			"User authentication is required",
		)
		return
	}

	validSession, err := h.service.ValidatePracticeSession(
		r.Context(),
		assessment.PracticeSessionID,
		assessment.ExerciseID,
		userID,
	)
	if err != nil {
		slog.Error(
			"failed to validate assessment ownership",
			"error", err,
			"assessment_id", assessmentID,
		)

		writeError(
			w,
			http.StatusInternalServerError,
			"Failed to validate assessment ownership",
		)
		return
	}

	if !validSession {
		writeError(w, http.StatusNotFound, "Assessment not found")
		return
	}

	writeJSON(w, http.StatusOK, assessment)
}