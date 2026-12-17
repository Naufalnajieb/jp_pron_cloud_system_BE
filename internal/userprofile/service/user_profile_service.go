package service

import (
	"context"
	"strings"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/userprofile/model"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/userprofile/repository"
)

// UserProfileService menjalankan aturan bisnis sederhana untuk profil belajar.
type UserProfileService struct {
	repository repository.UserProfileRepository
}

func NewUserProfileService(
	repo repository.UserProfileRepository,
) *UserProfileService {
	return &UserProfileService{repository: repo}
}

func (s *UserProfileService) GetOrCreate(
	ctx context.Context,
	userID string,
	fallbackName string,
) (*model.UserProfile, error) {
	userID = strings.TrimSpace(userID)
	fallbackName = strings.TrimSpace(fallbackName)

	if userID == "" || len(userID) > 255 {
		return nil, model.ErrInvalidInput
	}

	if fallbackName == "" {
		fallbackName = "Learner"
	}

	if runes := []rune(fallbackName); len(runes) > 80 {
		fallbackName = string(runes[:80])
	}

	return s.repository.GetOrCreate(ctx, userID, fallbackName)
}

func (s *UserProfileService) Update(
	ctx context.Context,
	userID string,
	input model.UpdateProfileInput,
) (*model.UserProfile, error) {
	userID = strings.TrimSpace(userID)
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	input.JLPTLevel = strings.ToUpper(strings.TrimSpace(input.JLPTLevel))

	if userID == "" || len(userID) > 255 ||
		input.DisplayName == "" || len([]rune(input.DisplayName)) > 80 {
		return nil, model.ErrInvalidInput
	}

	switch input.JLPTLevel {
	case "N5", "N4", "N3", "N2", "N1":
	default:
		return nil, model.ErrInvalidInput
	}

	if input.DailyGoalMinutes < 5 || input.DailyGoalMinutes > 180 {
		return nil, model.ErrInvalidInput
	}

	return s.repository.Update(ctx, userID, input)
}