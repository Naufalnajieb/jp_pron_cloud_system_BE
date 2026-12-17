package repository

import (
	"context"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/userprofile/model"
)

// UserProfileRepository mendefinisikan penyimpanan profil pengguna.
type UserProfileRepository interface {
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