package routes

import (
	"net/http"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/userprofile/handler"
)

func Register(
	mux *http.ServeMux,
	profileHandler *handler.UserProfileHandler,
) {
	mux.HandleFunc("GET /api/v1/users/me", profileHandler.GetMe)
	mux.HandleFunc("PUT /api/v1/users/me", profileHandler.UpdateMe)
}