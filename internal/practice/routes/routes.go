package routes

import (
    "net/http"

    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/practice/handler"
)

// Register mendaftarkan seluruh endpoint Practice Session Service.
func Register(mux *http.ServeMux, sessionHandler *handler.SessionHandler) {
    mux.HandleFunc("POST /api/v1/sessions", sessionHandler.Create)
    mux.HandleFunc("GET /api/v1/sessions/{id}", sessionHandler.GetByID)
    mux.HandleFunc("POST /api/v1/sessions/{id}/complete", sessionHandler.Complete)
}