package service

import (
	"context"
	"encoding/json"
	"math"
	"testing"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/model"
)

func TestCompleteRejectsNonFiniteScores(t *testing.T) {
	testCases := []struct {
		name  string
		score float64
	}{
		{name: "not a number", score: math.NaN()},
		{name: "positive infinity", score: math.Inf(1)},
		{name: "negative infinity", score: math.Inf(-1)},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			repo := &fakeAssessmentRepository{}
			service := NewAssessmentService(repo)

			_, err := service.Complete(
				context.Background(),
				"11111111-2222-4333-8444-555555555555",
				model.AssessmentResult{
					PronunciationScore: testCase.score,
					Feedback: json.RawMessage(
						`{"provider":"test"}`,
					),
				},
			)

			if err != model.ErrInvalidInput {
				t.Fatalf("expected ErrInvalidInput, got %v", err)
			}

			if repo.completeCalled {
				t.Fatal("repository must not receive a non-finite score")
			}
		})
	}
}