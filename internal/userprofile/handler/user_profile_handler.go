package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/platform/auth"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/userprofile/model"
)

type UserProfileUseCase interface {
	GetOrCreate(
		ctx context.Context,
		userID string,
		fallbackName string,
	) (*model.UserProfile, error)

	Update(
		ctx context.Context,
		userID string,
		input model.UpdateProfileInput,
	) (*model.UserProfile, error)
}

type UserProfileHandler struct {
	service UserProfileUseCase
}

func NewUserProfileHandler(
	svc UserProfileUseCase,
) *UserProfileHandler {
	return &UserProfileHandler{service: svc}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func decodeJSON(
	w http.ResponseWriter,
	r *http.Request,
	destination any,
) error {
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

// authenticatedPrincipal memastikan profil selalu ditentukan oleh Cognito sub.
func authenticatedPrincipal(
	w http.ResponseWriter,
	r *http.Request,
) (auth.Principal, bool) {
	principal, ok := auth.PrincipalFromContext(r.Context())

	if !ok || strings.TrimSpace(principal.Subject) == "" {
		writeError(w, http.StatusUnauthorized, "authentication is required")
		return auth.Principal{}, false
	}

	return principal, true
}

func fallbackDisplayName(username string) string {
	username = strings.TrimSpace(username)

	if at := strings.Index(username, "@"); at > 0 {
		username = username[:at]
	}

	if username == "" {
		return "Learner"
	}

	return username
}

func (h *UserProfileHandler) GetMe(
	w http.ResponseWriter,
	r *http.Request,
) {
	principal, ok := authenticatedPrincipal(w, r)
	if !ok {
		return
	}

	profile, err := h.service.GetOrCreate(
		r.Context(),
		principal.Subject,
		fallbackDisplayName(principal.Username),
	)

	if err != nil {
		if errors.Is(err, model.ErrInvalidInput) {
			writeError(w, http.StatusBadRequest, "invalid profile identity")
			return
		}

		writeError(w, http.StatusInternalServerError, "failed to load user profile")
		return
	}

	writeJSON(w, http.StatusOK, profile)
}

func (h *UserProfileHandler) UpdateMe(
	w http.ResponseWriter,
	r *http.Request,
) {
	principal, ok := authenticatedPrincipal(w, r)
	if !ok {
		return
	}

	var input model.UpdateProfileInput

	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request body")
		return
	}

	// Pastikan baris profil sudah tersedia sebelum pembaruan.
	if _, err := h.service.GetOrCreate(
		r.Context(),
		principal.Subject,
		fallbackDisplayName(principal.Username),
	); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to prepare user profile")
		return
	}

	profile, err := h.service.Update(
		r.Context(),
		principal.Subject,
		input,
	)

	if err != nil {
		if errors.Is(err, model.ErrInvalidInput) {
			writeError(w, http.StatusBadRequest, "invalid profile data")
			return
		}

		writeError(w, http.StatusInternalServerError, "failed to update user profile")
		return
	}

	writeJSON(w, http.StatusOK, profile)
}