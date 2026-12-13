package processor

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/model"
)

// TestPronunciadaProcessorProcess memastikan audio dan teks referensi dikirim dengan benar.
func TestPronunciadaProcessorProcess(t *testing.T) {
	exerciseID := "10000000-0000-4000-8000-000000000001"
	referenceText := "私は学生です。"
	audioContent := "sample ogg audio bytes"

	learningServer := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Errorf("expected GET request, got %s", r.Method)
			}

			if r.URL.Path != "/api/v1/exercises/"+exerciseID {
				t.Errorf("unexpected learning service path: %s", r.URL.Path)
			}

			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(
				`{"data":{"sentence_ja":"私は学生です。"}}`,
			))
		},
	))
	defer learningServer.Close()

	var receivedText string
	var receivedLanguage string
	var receivedAudio string

	scoringServer := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Errorf("expected POST request, got %s", r.Method)
			}

			if r.URL.Path != "/v1/score" {
				t.Errorf("unexpected scoring path: %s", r.URL.Path)
			}

			if err := r.ParseMultipartForm(12 << 20); err != nil {
				t.Errorf("parse multipart form: %v", err)
				http.Error(w, "invalid multipart request", http.StatusBadRequest)
				return
			}

			receivedText = r.FormValue("text")
			receivedLanguage = r.FormValue("lang")

			audioFile, _, err := r.FormFile("audio")
			if err != nil {
				t.Errorf("read audio form file: %v", err)
				http.Error(w, "audio is required", http.StatusBadRequest)
				return
			}
			defer audioFile.Close()

			audioData, err := io.ReadAll(audioFile)
			if err != nil {
				t.Errorf("read audio content: %v", err)
				http.Error(w, "failed to read audio", http.StatusBadRequest)
				return
			}

			receivedAudio = string(audioData)

			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(
				`{"scores":{"accuracy":0.43,"fluency":0.52,"prosodic":0.49,"total":0.413}}`,
			))
		},
	))
	defer scoringServer.Close()

	audioProcessor, err := NewPronunciadaProcessor(
		learningServer.URL,
		scoringServer.URL,
		nil,
	)
	if err != nil {
		t.Fatalf("create Pronunciada processor: %v", err)
	}

	assessment := &model.SpeechAssessment{
		ID:         "assessment-1",
		ExerciseID: exerciseID,
		AudioKey:   "audio/test.ogg",
	}

	result, err := audioProcessor.Process(
		context.Background(),
		assessment,
		strings.NewReader(audioContent),
	)
	if err != nil {
		t.Fatalf("process audio: %v", err)
	}

	if receivedText != referenceText {
		t.Errorf("expected reference text %q, got %q", referenceText, receivedText)
	}

	if receivedLanguage != "ja" {
		t.Errorf("expected language ja, got %q", receivedLanguage)
	}

	if receivedAudio != audioContent {
		t.Errorf("expected audio %q, got %q", audioContent, receivedAudio)
	}

	expectedScore := 41.3
	if result.PronunciationScore < expectedScore-0.01 ||
		result.PronunciationScore > expectedScore+0.01 {
		t.Errorf(
			"expected pronunciation score near %.2f, got %.3f",
			expectedScore,
			result.PronunciationScore,
		)
	}

	if result.RecognizedText != "" {
		t.Error("recognized text should remain empty because Pronunciada does not return an ASR transcript")
	}

	if !json.Valid(result.Feedback) {
		t.Error("expected valid JSON feedback")
	}
}

// TestCreateScoringRequestRejectsUnsupportedAudio memastikan format audio tidak didukung ditolak.
func TestCreateScoringRequestRejectsUnsupportedAudio(t *testing.T) {
	_, _, err := createScoringRequest(
		strings.NewReader("sample audio"),
		"audio/test.flac",
		"私は学生です。",
	)

	if err == nil {
		t.Error("expected unsupported audio extension error")
	}
}
