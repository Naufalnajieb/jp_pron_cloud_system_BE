package worker

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/model"
)

type fakeAssessmentRepository struct {
	assessment      *model.SpeechAssessment
	claimCalled     bool
	completeCalled  bool
	failCalled      bool
	completedResult model.AssessmentResult
	failureMessage  string
	retryCalled bool
}

// ClaimNextQueued menyediakan satu assessment untuk pengujian worker.
func (f *fakeAssessmentRepository) ClaimNextQueued(
	_ context.Context,
) (*model.SpeechAssessment, error) {
	f.claimCalled = true

	assessment := f.assessment
	f.assessment = nil

	return assessment, nil
}

// Complete menyimpan hasil pemrosesan pada mock repository.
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

// Fail menyimpan alasan kegagalan pada mock repository.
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

type fakeAudioStorage struct {
	content   string
	openErr   error
	openedKey string
}

// Save memenuhi interface AudioStorage untuk kebutuhan pengujian.
func (f *fakeAudioStorage) Save(
	_ context.Context,
	_ io.Reader,
	_ string,
) (string, error) {
	return "audio/test.ogg", nil
}

// Open memberikan stream audio tiruan kepada worker.
func (f *fakeAudioStorage) Open(
	_ context.Context,
	key string,
) (io.ReadCloser, error) {
	f.openedKey = key

	if f.openErr != nil {
		return nil, f.openErr
	}

	return io.NopCloser(strings.NewReader(f.content)), nil
}

// Delete memenuhi interface AudioStorage untuk kebutuhan pengujian.
func (f *fakeAudioStorage) Delete(
	_ context.Context,
	_ string,
) error {
	return nil
}

type fakeProcessor struct {
	result        model.AssessmentResult
	err           error
	called        bool
	receivedAudio string
}

// Process membaca stream audio dan mengembalikan hasil tiruan untuk test.
func (f *fakeProcessor) Process(
	_ context.Context,
	_ *model.SpeechAssessment,
	audio io.Reader,
) (model.AssessmentResult, error) {
	f.called = true

	audioData, err := io.ReadAll(audio)
	if err != nil {
		return model.AssessmentResult{}, err
	}

	f.receivedAudio = string(audioData)

	return f.result, f.err
}

// TestProcessNextReadsAudioAndCompletesAssessment memastikan worker membuka file dan mengirim stream ke processor.
func TestProcessNextReadsAudioAndCompletesAssessment(t *testing.T) {
	repo := &fakeAssessmentRepository{
		assessment: &model.SpeechAssessment{
			ID:       "assessment-1",
			AudioKey: "audio/test.ogg",
			Status:   model.StatusProcessing,
		},
	}

	audioStorage := &fakeAudioStorage{
		content: "sample ogg audio bytes",
	}

	expectedResult := model.AssessmentResult{
		RecognizedText:     "こんにちは",
		PronunciationScore: 90,
		Feedback:           json.RawMessage(`{"test":true}`),
	}

	audioProcessor := &fakeProcessor{
		result: expectedResult,
	}

	assessmentWorker := NewAssessmentWorker(
		repo,
		audioStorage,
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

	if audioStorage.openedKey != "audio/test.ogg" {
		t.Errorf("unexpected audio key: %s", audioStorage.openedKey)
	}

	if !audioProcessor.called {
		t.Error("expected processor to be called")
	}

	if audioProcessor.receivedAudio != audioStorage.content {
		t.Errorf(
			"expected audio content %q, got %q",
			audioStorage.content,
			audioProcessor.receivedAudio,
		)
	}

	if !repo.completeCalled {
		t.Error("expected repository Complete to be called")
	}

	if repo.retryCalled {
		t.Error("repository Retry must not be called for successful processing")
	}

	if repo.completedResult.RecognizedText != expectedResult.RecognizedText {
		t.Error("unexpected recognized text")
	}
}

// TestProcessNextMarksAssessmentFailedWhenAudioCannotBeOpened memastikan kegagalan storage dicatat.
func TestProcessNextMarksAssessmentFailedWhenAudioCannotBeOpened(t *testing.T) {
	repo := &fakeAssessmentRepository{
		assessment: &model.SpeechAssessment{
			ID:       "assessment-2",
			AudioKey: "audio/missing.ogg",
			Status:   model.StatusProcessing,
		},
	}

	audioStorage := &fakeAudioStorage{
		openErr: errors.New("audio file not found"),
	}

	audioProcessor := &fakeProcessor{}

	assessmentWorker := NewAssessmentWorker(
		repo,
		audioStorage,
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

	if !repo.retryCalled {
		t.Error("expected repository Retry to be called")
	}

	if audioProcessor.called {
		t.Error("processor should not be called when audio cannot be opened")
	}

	if repo.completeCalled {
		t.Error("repository Complete should not be called")
	}
}

// TestProcessNextMarksAssessmentFailed memastikan error processor dicatat.
func TestProcessNextMarksAssessmentFailed(t *testing.T) {
	repo := &fakeAssessmentRepository{
		assessment: &model.SpeechAssessment{
			ID:       "assessment-3",
			AudioKey: "audio/test.ogg",
			Status:   model.StatusProcessing,
		},
	}

	audioStorage := &fakeAudioStorage{
		content: "sample audio bytes",
	}

	audioProcessor := &fakeProcessor{
		err: errors.New("audio processor unavailable"),
	}

	assessmentWorker := NewAssessmentWorker(
		repo,
		audioStorage,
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

	if !repo.retryCalled {
		t.Error("expected repository Retry to be called")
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
	audioStorage := &fakeAudioStorage{}
	audioProcessor := &fakeProcessor{}

	assessmentWorker := NewAssessmentWorker(
		repo,
		audioStorage,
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

	if audioStorage.openedKey != "" {
		t.Error("storage should not be opened when queue is empty")
	}

	if audioProcessor.called {
		t.Error("processor should not be called")
	}
}

// Retry merekam pemanggilan retry pada fake repository.
func (f *fakeAssessmentRepository) Retry(
    _ context.Context,
    id string,
    message string,
) (*model.SpeechAssessment, error) {
    f.retryCalled = true
    f.failureMessage = message

    return &model.SpeechAssessment{
        ID: id,
        Status: model.StatusQueued,
    }, nil
}