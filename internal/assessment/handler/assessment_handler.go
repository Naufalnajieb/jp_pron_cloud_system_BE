package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/model"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/platform/storage"
)

// AssessmentUseCase mendefinisikan operasi service yang dibutuhkan handler.
type AssessmentUseCase interface {
	Create(ctx context.Context, input model.CreateAssessmentInput) (*model.SpeechAssessment, error)
	GetByID(ctx context.Context, id string) (*model.SpeechAssessment, error)
}

// AssessmentHandler menangani HTTP request untuk penilaian pelafalan.
type AssessmentHandler struct {
	service      AssessmentUseCase
	audioStorage storage.AudioStorage
}

// NewAssessmentHandler membuat handler dengan service dan storage yang digunakan.
func NewAssessmentHandler(
	assessmentService AssessmentUseCase,
	audioStorage storage.AudioStorage,
) *AssessmentHandler {
	return &AssessmentHandler{
		service:      assessmentService,
		audioStorage: audioStorage,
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

// getAudioExtension memetakan MIME type audio ke ekstensi file yang didukung.
func getAudioExtension(contentType string) (string, error) {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return "", err
	}

	switch mediaType {
	case "audio/webm", "video/webm":
		return ".webm", nil
	case "audio/wav", "audio/x-wav", "audio/wave":
		return ".wav", nil
	case "audio/mpeg":
		return ".mp3", nil
	case "audio/mp4":
		return ".m4a", nil
	case "audio/ogg", "application/ogg":
		return ".ogg", nil
	default:
		return "", errors.New("unsupported audio content type")
	}
}

// UploadAudio menerima rekaman audio dan membuat assessment baru.
func (h *AssessmentHandler) UploadAudio(w http.ResponseWriter, r *http.Request) {
	if h.audioStorage == nil {
		writeError(w, http.StatusServiceUnavailable, "audio storage is unavailable")
		return
	}

	// Membatasi ukuran keseluruhan request, termasuk metadata multipart.
	r.Body = http.MaxBytesReader(
		w,
		r.Body,
		storage.MaxAudioSize+(1<<20),
	)

	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			writeError(w, http.StatusRequestEntityTooLarge, "audio file is too large")
			return
		}

		writeError(w, http.StatusBadRequest, "invalid multipart request")
		return
	}

	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	audioFile, fileHeader, err := r.FormFile("audio")
	if err != nil {
		writeError(w, http.StatusBadRequest, "audio file is required")
		return
	}
	defer audioFile.Close()

	if fileHeader.Size <= 0 {
		writeError(w, http.StatusBadRequest, "audio file is empty")
		return
	}

	if fileHeader.Size > storage.MaxAudioSize {
		writeError(w, http.StatusRequestEntityTooLarge, "audio file is too large")
		return
	}

	extension, err := getAudioExtension(
		fileHeader.Header.Get("Content-Type"),
	)
	if err != nil {
		writeError(w, http.StatusUnsupportedMediaType, "unsupported audio format")
		return
	}

	input := model.CreateAssessmentInput{
		PracticeSessionID: r.FormValue("practice_session_id"),
		ExerciseID:        r.FormValue("exercise_id"),
	}

	// Menyimpan file dan mendapatkan object key untuk database.
	audioKey, err := h.audioStorage.Save(
		r.Context(),
		audioFile,
		extension,
	)
	if errors.Is(err, storage.ErrAudioTooLarge) {
		writeError(w, http.StatusRequestEntityTooLarge, "audio file is too large")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to store audio file")
		return
	}

	input.AudioKey = audioKey

	// Membuat record assessment setelah file berhasil disimpan.
	assessment, err := h.service.Create(r.Context(), input)
	if err != nil {
		// Menghapus file jika pembuatan record assessment gagal.
		_ = h.audioStorage.Delete(context.Background(), audioKey)
		handleServiceError(w, err)
		return
	}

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
