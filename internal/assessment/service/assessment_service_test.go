
package service

import (
	"context"
	"errors"
	"testing"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/model"
	"encoding/json"
)

// fakeAssessmentRepository digunakan untuk menguji service tanpa database.
type fakeAssessmentRepository struct {
	createResult *model.SpeechAssessment
	getResult *model.SpeechAssessment
	processingResult *model.SpeechAssessment
	completeResult *model.SpeechAssessment
	failResult *model.SpeechAssessment

	createCalled bool
	getCalled bool
	processingCalled bool
	completeCalled bool
	failCalled bool

	lastInput model.CreateAssessmentInput
	lastID string
	lastResult model.AssessmentResult
	lastMessage string

	createError error
	getError error
	processingError error
	completeError error
	failError error
}

// Create mengembalikan hasil pembuatan assessment simulasi.
func (r *fakeAssessmentRepository) Create(
	ctx context.Context,
	input model.CreateAssessmentInput,
) (*model.SpeechAssessment, error) {
	r.createCalled = true
	r.lastInput = input
	return r.createResult, r.createError
}

// GetByID mengambil assessment berdasarkan ID simulasi.
func (r *fakeAssessmentRepository) GetByID(
	ctx context.Context,
	id string,
) (*model.SpeechAssessment, error) {
	r.getCalled = true
	r.lastID = id
	return r.getResult, r.getError
}

// MarkProcessing menyimulasikan perubahan status menjadi processing.
func (r *fakeAssessmentRepository) MarkProcessing(
	ctx context.Context,
	id string,
) (*model.SpeechAssessment, error) {
	r.processingCalled = true
	r.lastID = id
	return r.processingResult, r.processingError
}

// Complete menyimulasikan penyimpanan hasil penilaian.
func (r *fakeAssessmentRepository) Complete(
	ctx context.Context,
	id string,
	result model.AssessmentResult,
) (*model.SpeechAssessment, error) {
	r.completeCalled = true
	r.lastID = id
	r.lastResult = result
	return r.completeResult, r.completeError
}

// Fail menyimulasikan pencatatan kegagalan pemrosesan.
func (r *fakeAssessmentRepository) Fail(
	ctx context.Context,
	id string,
	message string,
) (*model.SpeechAssessment, error) {
	r.failCalled = true
	r.lastID = id
	r.lastMessage = message
	return r.failResult, r.failError
}

// TestCreateReturnsAssessment memastikan permintaan penilaian berhasil dibuat.
func TestCreateReturnsAssessment(t *testing.T) {
	input := model.CreateAssessmentInput{
		PracticeSessionID: "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		ExerciseID: "d978567d-bea1-4c98-a3ac-8b9aa4a1e8e0",
		AudioKey: "recordings/sample-audio.wav",
	}

	expected := &model.SpeechAssessment{
		ID: "11111111-2222-4333-8444-555555555555",
		Status: model.StatusQueued,
	}

	repo := &fakeAssessmentRepository{
		createResult: expected,
	}

	svc := NewAssessmentService(repo)

	result, err := svc.Create(context.Background(), input)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.ID != expected.ID {
		t.Errorf("expected assessment ID %s, got %s", expected.ID, result.ID)
	}

	if result.Status != model.StatusQueued {
		t.Errorf("expected status queued, got %s", result.Status)
	}

	if !repo.createCalled {
		t.Error("expected repository Create to be called")
	}
}

// TestCreateRejectsInvalidInput memastikan input yang tidak valid ditolak.
func TestCreateRejectsInvalidInput(t *testing.T) {
	testCases := []struct {
		name string
		input model.CreateAssessmentInput
	}{
		{
			name: "invalid practice session ID",
			input: model.CreateAssessmentInput{
				PracticeSessionID: "invalid-id",
				ExerciseID: "d978567d-bea1-4c98-a3ac-8b9aa4a1e8e0",
				AudioKey: "recordings/sample.wav",
			},
		},
		{
			name: "invalid exercise ID",
			input: model.CreateAssessmentInput{
				PracticeSessionID: "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
				ExerciseID: "invalid-id",
				AudioKey: "recordings/sample.wav",
			},
		},
		{
			name: "empty audio key",
			input: model.CreateAssessmentInput{
				PracticeSessionID: "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
				ExerciseID: "d978567d-bea1-4c98-a3ac-8b9aa4a1e8e0",
				AudioKey: "",
			},
		},
		{
			name: "audio key contains URL",
			input: model.CreateAssessmentInput{
				PracticeSessionID: "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
				ExerciseID: "d978567d-bea1-4c98-a3ac-8b9aa4a1e8e0",
				AudioKey: "https://example.com/audio.wav",
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			repo := &fakeAssessmentRepository{}
			svc := NewAssessmentService(repo)

			_, err := svc.Create(context.Background(), testCase.input)

			if !errors.Is(err, model.ErrInvalidInput) {
				t.Errorf("expected ErrInvalidInput, got %v", err)
			}

			if repo.createCalled {
				t.Error("repository Create should not be called")
			}
		})
	}
}

// TestGetByIDReturnsAssessment memastikan assessment berhasil diambil.
func TestGetByIDReturnsAssessment(t *testing.T) {
	assessmentID := "11111111-2222-4333-8444-555555555555"

	expected := &model.SpeechAssessment{
		ID: assessmentID,
		Status: model.StatusQueued,
	}

	repo := &fakeAssessmentRepository{
		getResult: expected,
	}

	svc := NewAssessmentService(repo)

	result, err := svc.GetByID(context.Background(), assessmentID)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.ID != assessmentID {
		t.Errorf("expected assessment ID %s, got %s", assessmentID, result.ID)
	}

	if !repo.getCalled {
		t.Error("expected repository GetByID to be called")
	}
}

// TestGetByIDRejectsInvalidID memastikan ID yang tidak valid ditolak.
func TestGetByIDRejectsInvalidID(t *testing.T) {
	repo := &fakeAssessmentRepository{}
	svc := NewAssessmentService(repo)

	_, err := svc.GetByID(context.Background(), "invalid-id")

	if !errors.Is(err, model.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}

	if repo.getCalled {
		t.Error("repository GetByID should not be called")
	}
}

// TestMarkProcessingReturnsAssessment memastikan status processing berhasil diperbarui.
func TestMarkProcessingReturnsAssessment(t *testing.T) {
	assessmentID := "11111111-2222-4333-8444-555555555555"

	expected := &model.SpeechAssessment{
		ID: assessmentID,
		Status: model.StatusProcessing,
	}

	repo := &fakeAssessmentRepository{
		processingResult: expected,
	}

	svc := NewAssessmentService(repo)

	result, err := svc.MarkProcessing(context.Background(), assessmentID)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.Status != model.StatusProcessing {
		t.Errorf("expected status processing, got %s", result.Status)
	}

	if !repo.processingCalled {
		t.Error("expected repository MarkProcessing to be called")
	}
}

// TestCompleteReturnsAssessment memastikan hasil penilaian berhasil disimpan.
func TestCompleteReturnsAssessment(t *testing.T) {
	assessmentID := "11111111-2222-4333-8444-555555555555"

	resultInput := model.AssessmentResult{
		RecognizedText: "こんにちは",
		PronunciationScore: 95,
		Feedback: json.RawMessage(`{"message":"Good pronunciation"}`),
	}

	expected := &model.SpeechAssessment{
		ID: assessmentID,
		Status: model.StatusCompleted,
		PronunciationScore: &resultInput.PronunciationScore,
	}

	repo := &fakeAssessmentRepository{
		completeResult: expected,
	}

	svc := NewAssessmentService(repo)

	result, err := svc.Complete(
		context.Background(),
		assessmentID,
		resultInput,
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.Status != model.StatusCompleted {
		t.Errorf("expected status completed, got %s", result.Status)
	}

	if !repo.completeCalled {
		t.Error("expected repository Complete to be called")
	}
}

// TestCompleteRejectsInvalidResult memastikan skor dan feedback yang tidak valid ditolak.
func TestCompleteRejectsInvalidResult(t *testing.T) {
	testCases := []struct {
		name string
		result model.AssessmentResult
	}{
		{
			name: "negative score",
			result: model.AssessmentResult{
				PronunciationScore: -1,
				Feedback: json.RawMessage(`{}`),
			},
		},
		{
			name: "score exceeds maximum",
			result: model.AssessmentResult{
				PronunciationScore: 101,
				Feedback: json.RawMessage(`{}`),
			},
		},
		{
			name: "invalid feedback JSON",
			result: model.AssessmentResult{
				PronunciationScore: 80,
				Feedback: json.RawMessage(`invalid-json`),
			},
		},
		{
			name: "empty feedback",
			result: model.AssessmentResult{
				PronunciationScore: 80,
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			repo := &fakeAssessmentRepository{}
			svc := NewAssessmentService(repo)

			_, err := svc.Complete(
				context.Background(),
				"11111111-2222-4333-8444-555555555555",
				testCase.result,
			)

			if !errors.Is(err, model.ErrInvalidInput) {
				t.Errorf("expected ErrInvalidInput, got %v", err)
			}

			if repo.completeCalled {
				t.Error("repository Complete should not be called")
			}
		})
	}
}

// TestFailReturnsAssessment memastikan kegagalan pemrosesan berhasil dicatat.
func TestFailReturnsAssessment(t *testing.T) {
	assessmentID := "11111111-2222-4333-8444-555555555555"

	expected := &model.SpeechAssessment{
		ID: assessmentID,
		Status: model.StatusFailed,
	}

	repo := &fakeAssessmentRepository{
		failResult: expected,
	}

	svc := NewAssessmentService(repo)

	result, err := svc.Fail(
		context.Background(),
		assessmentID,
		"audio processing failed",
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.Status != model.StatusFailed {
		t.Errorf("expected status failed, got %s", result.Status)
	}

	if !repo.failCalled {
		t.Error("expected repository Fail to be called")
	}
}

// TestFailRejectsEmptyMessage memastikan pesan kegagalan tidak boleh kosong.
func TestFailRejectsEmptyMessage(t *testing.T) {
	repo := &fakeAssessmentRepository{}
	svc := NewAssessmentService(repo)

	_, err := svc.Fail(
		context.Background(),
		"11111111-2222-4333-8444-555555555555",
		"   ",
	)

	if !errors.Is(err, model.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}

	if repo.failCalled {
		t.Error("repository Fail should not be called")
	}
}

// ClaimNextQueued merupakan implementasi mock untuk mengambil assessment antrean.
func (f *fakeAssessmentRepository) ClaimNextQueued(
    _ context.Context,
) (*model.SpeechAssessment, error) {
    return nil, nil
}

// ValidatePracticeSession menyediakan hasil validasi sesi untuk unit test.
func (f *fakeAssessmentRepository) ValidatePracticeSession(
    _ context.Context,
    _ string,
    _ string,
    _ string,
) (bool, error) {
    return true, nil
}