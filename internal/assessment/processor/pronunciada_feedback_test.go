package processor

import (
	"encoding/json"
	"math"
	"testing"
)

func TestBuildFeedbackSupportsNativeProbResponse(t *testing.T) {
	body := []byte(`{
		"prob": 0.4135,
		"fluency": 0.5225,
		"completeness": 0.6667,
		"warnings": ["audio may be clipped"],
		"words": [{"word":"今日","prob":0.31,"phones":[]}]
	}`)

	score, feedbackJSON, err := buildFeedback(body)
	if err != nil {
		t.Fatalf("buildFeedback returned error: %v", err)
	}

	if math.Abs(score-41.35) > 0.001 {
		t.Fatalf("expected total score 41.35, got %.4f", score)
	}

	var feedback struct {
		Provider      string             `json:"provider"`
		ScoreScale    string             `json:"score_scale"`
		Scores        map[string]float64 `json:"scores"`
		AudioWarnings []string           `json:"audio_warnings"`

		EngineResponse struct {
			Words []struct {
				Word string `json:"word"`
			} `json:"words"`
		} `json:"engine_response"`
	}

	if err := json.Unmarshal(feedbackJSON, &feedback); err != nil {
		t.Fatalf("decode normalized feedback: %v", err)
	}

	if feedback.Provider != "pronunciada" ||
		feedback.ScoreScale != "0-100" {
		t.Fatalf("unexpected feedback metadata: %+v", feedback)
	}

	if math.Abs(feedback.Scores["fluency"]-52.25) > 0.001 {
		t.Fatalf(
			"expected fluency 52.25, got %.4f",
			feedback.Scores["fluency"],
		)
	}

	if len(feedback.EngineResponse.Words) != 1 ||
		feedback.EngineResponse.Words[0].Word != "今日" {
		t.Fatal("raw word-level feedback was not preserved")
	}

	if len(feedback.AudioWarnings) != 1 ||
		feedback.AudioWarnings[0] != "audio may be clipped" {
		t.Fatal("audio quality warnings were not exposed")
	}
}

func TestBuildFeedbackSupportsScoresTotalResponse(t *testing.T) {
	body := []byte(`{
		"scores": {
			"total": 0.4135,
			"accuracy": 0.434,
			"fluency": 0.5225,
			"prosodic": 0.4913,
			"completeness": 0.6667
		}
	}`)

	score, feedback, err := buildFeedback(body)
	if err != nil {
		t.Fatalf("buildFeedback returned error: %v", err)
	}

	if math.Abs(score-41.35) > 0.001 {
		t.Fatalf("expected total score 41.35, got %.4f", score)
	}

	var decoded struct {
		Scores map[string]float64 `json:"scores"`
	}
	if err := json.Unmarshal(feedback, &decoded); err != nil {
		t.Fatal(err)
	}

	if math.Abs(decoded.Scores["accuracy"]-43.4) > 0.001 {
		t.Fatalf("expected accuracy 43.4, got %.4f", decoded.Scores["accuracy"])
	}

	if math.Abs(decoded.Scores["prosodic"]-49.13) > 0.001 {
		t.Fatalf("expected prosodic 49.13, got %.4f", decoded.Scores["prosodic"])
	}
}

func TestBuildFeedbackRejectsInvalidTotal(t *testing.T) {
	testCases := []struct {
		name string
		body string
	}{
		{name: "missing", body: `{"words":[]}`},
		{name: "negative", body: `{"prob":-0.1}`},
		{name: "greater than one", body: `{"prob":1.1}`},
		{name: "nan string", body: `{"prob":"NaN"}`},
		{name: "invalid total", body: `{"scores":{"total":1.2}}`},
		{name: "null total", body: `{"scores":{"total":null}}`},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if _, _, err := buildFeedback([]byte(testCase.body)); err == nil {
				t.Fatal("expected invalid score response to be rejected")
			}
		})
	}
}

func TestBuildFeedbackPrefersNativeProbOverLegacyTotal(t *testing.T) {
	body := []byte(`{
		"prob": 0.4135,
		"scores": {
			"total": 0.7821,
			"accuracy": 0.434
		}
	}`)

	score, feedbackJSON, err := buildFeedback(body)
	if err != nil {
		t.Fatalf("buildFeedback returned error: %v", err)
	}

	if math.Abs(score-41.35) > 0.001 {
		t.Fatalf("expected native prob score 41.35, got %.4f", score)
	}

	var feedback struct {
		Scores map[string]float64 `json:"scores"`
	}

	if err := json.Unmarshal(feedbackJSON, &feedback); err != nil {
		t.Fatal(err)
	}

	if math.Abs(feedback.Scores["total"]-41.35) > 0.001 {
		t.Fatalf("expected total 41.35, got %.4f", feedback.Scores["total"])
	}
}