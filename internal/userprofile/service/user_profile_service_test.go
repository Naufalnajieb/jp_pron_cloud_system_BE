package service

import (
	"context"
	"strings"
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
		UserID:           userID,
		DisplayName:      fallbackName,
		DailyGoalMinutes: 15,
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
		DailyGoalMinutes: input.DailyGoalMinutes,
	}, nil
}

func TestGetOrCreateNormalizesIdentityAndName(t *testing.T) {
	repo := &fakeUserProfileRepository{}
	svc := NewUserProfileService(repo)

	profile, err := svc.GetOrCreate(
		context.Background(),
		"  cognito-subject  ",
		"  Naufal  ",
	)
	if err != nil {
		t.Fatalf("GetOrCreate() error = %v", err)
	}

	if repo.getUserID != "cognito-subject" {
		t.Errorf(
			"user ID = %q, want cognito-subject",
			repo.getUserID,
		)
	}

	if repo.getFallbackName != "Naufal" {
		t.Errorf(
			"fallback name = %q, want Naufal",
			repo.getFallbackName,
		)
	}

	if profile.UserID != "cognito-subject" {
		t.Errorf(
			"profile user ID = %q, want cognito-subject",
			profile.UserID,
		)
	}
}

func TestGetOrCreateUsesDefaultName(t *testing.T) {
	repo := &fakeUserProfileRepository{}
	svc := NewUserProfileService(repo)

	profile, err := svc.GetOrCreate(
		context.Background(),
		"subject-001",
		"   ",
	)
	if err != nil {
		t.Fatalf("GetOrCreate() error = %v", err)
	}

	if profile.DisplayName != "Learner" {
		t.Errorf(
			"display name = %q, want Learner",
			profile.DisplayName,
		)
	}
}

func TestGetOrCreateTruncatesLongName(t *testing.T) {
	repo := &fakeUserProfileRepository{}
	svc := NewUserProfileService(repo)

	name := strings.Repeat("A", 100)

	profile, err := svc.GetOrCreate(
		context.Background(),
		"subject-001",
		name,
	)
	if err != nil {
		t.Fatalf("GetOrCreate() error = %v", err)
	}

	if len([]rune(profile.DisplayName)) != 80 {
		t.Errorf(
			"display name length = %d, want 80",
			len([]rune(profile.DisplayName)),
		)
	}
}

func TestGetOrCreateRejectsInvalidUserID(t *testing.T) {
	repo := &fakeUserProfileRepository{}
	svc := NewUserProfileService(repo)

	_, err := svc.GetOrCreate(
		context.Background(),
		"   ",
		"Learner",
	)

	if err != model.ErrInvalidInput {
		t.Fatalf(
			"error = %v, want ErrInvalidInput",
			err,
		)
	}
}

func TestUpdateNormalizesAndPersistsInput(t *testing.T) {
	repo := &fakeUserProfileRepository{}
	svc := NewUserProfileService(repo)

	profile, err := svc.Update(
		context.Background(),
		" subject-001 ",
		model.UpdateProfileInput{
			DisplayName:      "  Naufal  ",
			DailyGoalMinutes: 30,
		},
	)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	if repo.updateUserID != "subject-001" {
		t.Errorf(
			"user ID = %q, want subject-001",
			repo.updateUserID,
		)
	}

	if repo.updateInput.DisplayName != "Naufal" {
		t.Errorf(
			"display name = %q, want Naufal",
			repo.updateInput.DisplayName,
		)
	}

	if profile.DailyGoalMinutes != 30 {
		t.Errorf(
			"daily goal = %d, want 30",
			profile.DailyGoalMinutes,
		)
	}
}

func TestUpdateRejectsInvalidInput(t *testing.T) {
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
				DailyGoalMinutes: 15,
			},
		},
		{
			name:   "empty display name",
			userID: "subject-001",
			input: model.UpdateProfileInput{
				DisplayName:      "   ",
				DailyGoalMinutes: 15,
			},
		},
		{
			name:   "display name too long",
			userID: "subject-001",
			input: model.UpdateProfileInput{
				DisplayName:      strings.Repeat("A", 81),
				DailyGoalMinutes: 15,
			},
		},
		{
			name:   "daily goal below minimum",
			userID: "subject-001",
			input: model.UpdateProfileInput{
				DisplayName:      "Learner",
				DailyGoalMinutes: 4,
			},
		},
		{
			name:   "daily goal above maximum",
			userID: "subject-001",
			input: model.UpdateProfileInput{
				DisplayName:      "Learner",
				DailyGoalMinutes: 181,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			svc := NewUserProfileService(
				&fakeUserProfileRepository{},
			)

			_, err := svc.Update(
				context.Background(),
				test.userID,
				test.input,
			)

			if err != model.ErrInvalidInput {
				t.Fatalf(
					"error = %v, want ErrInvalidInput",
					err,
				)
			}
		})
	}
}