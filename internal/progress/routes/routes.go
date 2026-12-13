package routes

import (
	"net/http"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/progress/handler"
)

// RegisterRoutes mendaftarkan endpoint Progress Service.
func RegisterRoutes(
	mux *http.ServeMux,
	progressHandler *handler.ProgressHandler,
) {
	mux.HandleFunc(
		"GET /api/v1/progress/{user_id}/summary",
		progressHandler.GetSummary,
	)

	mux.HandleFunc(
		"GET /api/v1/progress/{user_id}/history",
		progressHandler.ListScoreHistory,
	)
}
