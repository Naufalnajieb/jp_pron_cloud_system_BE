package routes

import (
	"net/http"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/handler"
)

// RegisterRoutes mendaftarkan endpoint Speech Assessment Service.
func RegisterRoutes(
	mux *http.ServeMux,
	assessmentHandler *handler.AssessmentHandler,
) {
	mux.HandleFunc("POST /api/v1/assessments", assessmentHandler.Create)
	mux.HandleFunc("POST /api/v1/assessments/upload", assessmentHandler.UploadAudio)
	mux.HandleFunc("GET /api/v1/assessments/{id}", assessmentHandler.GetByID)
}
