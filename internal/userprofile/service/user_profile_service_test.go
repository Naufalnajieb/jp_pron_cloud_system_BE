package service

import (
	"context"
	"testing"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/userprofile/model"
)

type fakeUserProfileRepository struct {
	getUserID       string
	getFallbackName string
	updateUserID    string
	updateInput     model.UpdateProfileInput
}

func (f *fakeUserProfileRepository) GetOrCreate(
	_ context.Context,
	userID string,
	fallbackName string,
) (*model.UserProfile, error) {
	f.getUserID = userID
	f.getFallbackName = fallbackName

	return &model.UserProfile{
		UserID:      userID,
		DisplayName: fallbackName,
		JLPTLevel:   "N5",
	}, nil
}

func (f *fakeUserProfileRepository) Update(
	_ context.Context,
	userID string,
	input model.UpdateProfileInput,
) (*model.UserProfile, error) {
	f.updateUserID = userID
	f.updateInput = input

	return &model.UserProfile{
		UserID:           userID,
		DisplayName:      input.DisplayName,
		JLPTLevel:        input.JLPTLevel,
		DailyGoalMinutes: input.DailyGoalMinutes,
	}, nil
}

func TestGetOrCreateNormalizesIdentityAndFallbackName(t *testing.T) {
	repo := &fakeUserProfileRepository{}
	profileService := NewUserProfileService(repo)

	profile, err := profileService.GetOrCreate(
		context.Background(),
		"  cognito-subject  ",
		"  Naufal  ",
	)
	if err != nil {
		t.Fatalf("GetOrCreate() error = %v", err)
	}

	if repo.getUserID != "cognito-subject" {
		t.Fatalf(
			"repository user ID = %q, want %q",
			repo.getUserID,
			"cognito-subject",
		)
	}

	if repo.getFallbackName != "Naufal" {
		t.Fatalf(
			"fallback name = %q, want %q",
			repo.getFallbackName,
			"Naufal",
		)
	}

	if profile.UserID != "cognito-subject" {
		t.Fatalf(
			"profile user ID = %q, want %q",
			profile.UserID,
			"cognito-subject",
		)
	}
}

func TestGetOrCreateUsesDefaultNameAndRejectsInvalidUserID(t *testing.T) {
	repo := &fakeUserProfileRepository{}
	profileService := NewUserProfileService(repo)

	profile, err := profileService.GetOrCreate(
		context.Background(),
		"subject-1",
		"   ",
	)
	if err != nil {
		t.Fatalf("GetOrCreate() error = %v", err)
	}

	if profile.DisplayName != "Learner" {
		t.Fatalf(
			"display name = %q, want Learner",
			profile.DisplayName,
		)
	}

	_, err = profileService.GetOrCreate(
		context.Background(),
		"   ",
		"Learner",
	)
	if err != model.ErrInvalidInput {
		t.Fatalf(
			"GetOrCreate(invalid user ID) error = %v, want ErrInvalidInput",
			err,
		)
	}
}

func TestUpdateNormalizesAndPersistsInput(t *testing.T) {
	repo := &fakeUserProfileRepository{}
	profileService := NewUserProfileService(repo)

	profile, err := profileService.Update(
		context.Background(),
		" subject-1 ",
		model.UpdateProfileInput{
			DisplayName:      "  Naufal  ",
			JLPTLevel:        " n4 ",
			DailyGoalMinutes: 30,
		},
	)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	if repo.updateUserID != "subject-1" {
		t.Fatalf(
			"repository user ID = %q, want subject-1",
			repo.updateUserID,
		)
	}

	if repo.updateInput.DisplayName != "Naufal" {
		t.Fatalf(
			"display name = %q, want Naufal",
			repo.updateInput.DisplayName,
		)
	}

	if repo.updateInput.JLPTLevel != "N4" {
		t.Fatalf(
			"JLPT level = %q, want N4",
			repo.updateInput.JLPTLevel,
		)
	}

	if profile.DailyGoalMinutes != 30 {
		t.Fatalf(
			"daily goal = %d, want 30",
			profile.DailyGoalMinutes,
		)
	}
}

func TestUpdateRejectsInvalidProfileValues(t *testing.T) {
	tests := []struct {
		name   string
		userID string
		input  model.UpdateProfileInput
	}{
		{
			name:   "empty user ID",
			userID: " ",
			input: model.UpdateProfileInput{
				DisplayName:      "Learner",
				JLPTLevel:        "N5",
				DailyGoalMinutes: 15,
			},
		},
		{
			name:   "empty display name",
			userID: "subject-1",
			input: model.UpdateProfileInput{
				DisplayName:      "  ",
				JLPTLevel:        "N5",
				DailyGoalMinutes: 15,
			},
		},
		{
			name:   "unsupported JLPT level",
			userID: "subject-1",
			input: model.UpdateProfileInput{
				DisplayName:      "Learner",
				JLPTLevel:        "N6",
				DailyGoalMinutes: 15,
			},
		},
		{
			name:   "goal below minimum",
			userID: "subject-1",
			input: model.UpdateProfileInput{
				DisplayName:      "Learner",
				JLPTLevel:        "N5",
				DailyGoalMinutes: 4,
			},
		},
		{
			name:   "goal above maximum",
			userID: "subject-1",
			input: model.UpdateProfileInput{
				DisplayName:      "Learner",
				JLPTLevel:        "N5",
				DailyGoalMinutes: 181,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			profileService := NewUserProfileService(
				&fakeUserProfileRepository{},
			)

			_, err := profileService.Update(
				context.Background(),
				test.userID,
				test.input,
			)

			if err != model.ErrInvalidInput {
				t.Fatalf(
					"Update() error = %v, want ErrInvalidInput",
					err,
				)
			}
		})
	}
}