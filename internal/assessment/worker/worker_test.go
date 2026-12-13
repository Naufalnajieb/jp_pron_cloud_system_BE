package worker

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/model"
)

type fakeAssessmentRepository struct {
	assessment *model.SpeechAssessment

	claimCalled    bool
	completeCalled bool
	failCalled     bool

	completedResult model.AssessmentResult
	failureMessage  string
}

func (f *fakeAssessmentRepository) ClaimNextQueued(
	_ context.Context,
) (*model.SpeechAssessment, error) {
	f.claimCalled = true

	assessment := f.assessment
	f.assessment = nil

	return assessment, nil
}

func (f *fakeAssessmentRepository) Complete(
	_ context.Context,
	id string,
	result model.AssessmentResult,
) (*model.SpeechAssessment, error) {
	f.completeCalled = true
	f.completedResult = result

	return &model.SpeechAssessment{
		ID:     id,
		Status: model.StatusCompleted,
	}, nil
}

func (f *fakeAssessmentRepository) Fail(
	_ context.Context,
	id string,
	message string,
) (*model.SpeechAssessment, error) {
	f.failCalled = true
	f.failureMessage = message

	return &model.SpeechAssessment{
		ID:     id,
		Status: model.StatusFailed,
	}, nil
}

type fakeProcessor struct {
	result model.AssessmentResult
	err    error
	called bool
}

func (f *fakeProcessor) Process(
	_ context.Context,
	_ *model.SpeechAssessment,
) (model.AssessmentResult, error) {
	f.called = true
	return f.result, f.err
}

// TestProcessNextCompletesAssessment memastikan hasil processor disimpan.
func TestProcessNextCompletesAssessment(t *testing.T) {
	repo := &fakeAssessmentRepository{
		assessment: &model.SpeechAssessment{
			ID:     "assessment-1",
			Status: model.StatusProcessing,
		},
	}

	expectedResult := model.AssessmentResult{
		RecognizedText:     "こんにちは",
		PronunciationScore: 90,
		Feedback:           json.RawMessage(`{"simulation":true}`),
	}

	audioProcessor := &fakeProcessor{
		result: expectedResult,
	}

	assessmentWorker := NewAssessmentWorker(
		repo,
		audioProcessor,
		time.Second,
		nil,
	)

	processed, err := assessmentWorker.ProcessNext(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !processed {
		t.Fatal("expected assessment to be processed")
	}

	if !repo.claimCalled {
		t.Error("expected repository ClaimNextQueued to be called")
	}

	if !audioProcessor.called {
		t.Error("expected processor to be called")
	}

	if !repo.completeCalled {
		t.Error("expected repository Complete to be called")
	}

	if repo.failCalled {
		t.Error("repository Fail should not be called")
	}

	if repo.completedResult.RecognizedText != expectedResult.RecognizedText {
		t.Error("unexpected recognized text")
	}
}

// TestProcessNextMarksAssessmentFailed memastikan error processor dicatat.
func TestProcessNextMarksAssessmentFailed(t *testing.T) {
	repo := &fakeAssessmentRepository{
		assessment: &model.SpeechAssessment{
			ID:     "assessment-2",
			Status: model.StatusProcessing,
		},
	}

	audioProcessor := &fakeProcessor{
		err: errors.New("audio processor unavailable"),
	}

	assessmentWorker := NewAssessmentWorker(
		repo,
		audioProcessor,
		time.Second,
		nil,
	)

	processed, err := assessmentWorker.ProcessNext(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !processed {
		t.Fatal("expected assessment to be processed")
	}

	if !repo.failCalled {
		t.Error("expected repository Fail to be called")
	}

	if repo.completeCalled {
		t.Error("repository Complete should not be called")
	}

	if repo.failureMessage != "audio processor unavailable" {
		t.Errorf("unexpected failure message: %s", repo.failureMessage)
	}
}

// TestProcessNextReturnsFalseWhenQueueIsEmpty memastikan antrean kosong ditangani.
func TestProcessNextReturnsFalseWhenQueueIsEmpty(t *testing.T) {
	repo := &fakeAssessmentRepository{}

	audioProcessor := &fakeProcessor{}

	assessmentWorker := NewAssessmentWorker(
		repo,
		audioProcessor,
		time.Second,
		nil,
	)

	processed, err := assessmentWorker.ProcessNext(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if processed {
		t.Error("expected no assessment to be processed")
	}

	if audioProcessor.called {
		t.Error("processor should not be called")
	}
}
