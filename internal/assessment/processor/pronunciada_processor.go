package processor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/model"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/platform/storage"
)

const (
	maxPronunciadaResponseSize int64 = 5 << 20
	maxLearningResponseSize    int64 = 1 << 20
)

type PronunciadaProcessor struct {
	learningServiceURL string
	pronunciadaURL     string
	httpClient         *http.Client
}

type learningExerciseResponse struct {
	Data struct {
		SentenceJA string `json:"sentence_ja"`
	} `json:"data"`
}

// pronunciadaHTTPResponse mendukung format respons native Pronunciada
// dan format scores.total yang digunakan oleh beberapa respons endpoint.
type pronunciadaHTTPResponse struct {
	Prob         *float64                   `json:"prob"`
	Accuracy     *float64                   `json:"accuracy"`
	Fluency      *float64                   `json:"fluency"`
	Prosodic     *float64                   `json:"prosodic"`
	Prosody      *float64                   `json:"prosody"`
	Completeness *float64                   `json:"completeness"`
	Scores       map[string]json.RawMessage `json:"scores"`
	Warnings     json.RawMessage            `json:"warnings"`
}

// pronunciationFeedback menyediakan kontrak feedback yang konsisten untuk frontend.
type pronunciationFeedback struct {
	Provider               string             `json:"provider"`
	ScoreScale             string             `json:"score_scale"`
	EngineDetailScoreScale string             `json:"engine_detail_score_scale"`
	ScoreInterpretation    string             `json:"score_interpretation"`
	Scores                 map[string]float64 `json:"scores"`
	Limitations            []string           `json:"limitations,omitempty"`
	AudioWarnings          json.RawMessage    `json:"audio_warnings,omitempty"`
	EngineResponse         json.RawMessage    `json:"engine_response"`
}

// NewPronunciadaProcessor membuat processor dengan koneksi ke Learning Service dan Pronunciada.
func NewPronunciadaProcessor(
	learningServiceURL string,
	pronunciadaURL string,
	httpClient *http.Client,
) (*PronunciadaProcessor, error) {
	if strings.TrimSpace(learningServiceURL) == "" {
		learningServiceURL = "http://127.0.0.1:8081"
	}

	if strings.TrimSpace(pronunciadaURL) == "" {
		pronunciadaURL = "http://127.0.0.1:8765"
	}

	learningURL, err := validateBaseURL(learningServiceURL)
	if err != nil {
		return nil, fmt.Errorf("invalid learning service URL: %w", err)
	}

	scoringURL, err := validateBaseURL(pronunciadaURL)
	if err != nil {
		return nil, fmt.Errorf("invalid Pronunciada URL: %w", err)
	}

	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: 90 * time.Second,
		}
	}

	return &PronunciadaProcessor{
		learningServiceURL: learningURL,
		pronunciadaURL:     scoringURL,
		httpClient:         httpClient,
	}, nil
}

// validateBaseURL memastikan alamat service menggunakan HTTP atau HTTPS.
func validateBaseURL(rawURL string) (string, error) {
	parsedURL, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return "", err
	}

	if parsedURL.Host == "" {
		return "", fmt.Errorf("URL host is required")
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return "", fmt.Errorf("URL scheme must be HTTP or HTTPS")
	}

	if parsedURL.User != nil ||
		parsedURL.RawQuery != "" ||
		parsedURL.Fragment != "" {
		return "", fmt.Errorf("URL must not contain credentials, query, or fragment")
	}

	return strings.TrimRight(parsedURL.String(), "/"), nil
}

// getReferenceText mengambil kalimat referensi dari Learning Content Service.
func (p *PronunciadaProcessor) getReferenceText(
	ctx context.Context,
	exerciseID string,
) (string, error) {
	endpoint := p.learningServiceURL +
		"/api/v1/exercises/" +
		url.PathEscape(exerciseID)

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
	)
	if err != nil {
		return "", err
	}

	request.Header.Set("Accept", "application/json")

	response, err := p.httpClient.Do(request)
	if err != nil {
		return "", fmt.Errorf("request learning service: %w", err)
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(
		io.LimitReader(response.Body, maxLearningResponseSize+1),
	)
	if err != nil {
		return "", fmt.Errorf("read learning service response: %w", err)
	}

	if int64(len(responseBody)) > maxLearningResponseSize {
		return "", fmt.Errorf("learning service response is too large")
	}

	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf(
			"learning service returned HTTP %d: %s",
			response.StatusCode,
			strings.TrimSpace(string(responseBody)),
		)
	}

	var exercise learningExerciseResponse
	if err := json.Unmarshal(responseBody, &exercise); err != nil {
		return "", fmt.Errorf("decode learning exercise: %w", err)
	}

	sentence := strings.TrimSpace(exercise.Data.SentenceJA)
	if sentence == "" {
		return "", fmt.Errorf("exercise reference sentence is empty")
	}

	return sentence, nil
}

// getAudioContentType menentukan MIME type berdasarkan ekstensi audio.
func getAudioContentType(extension string) (string, error) {
	switch strings.ToLower(extension) {
	case ".ogg":
		return "audio/ogg", nil
	case ".webm":
		return "audio/webm", nil
	case ".wav":
		return "audio/wav", nil
	case ".mp3":
		return "audio/mpeg", nil
	case ".m4a":
		return "audio/mp4", nil
	default:
		return "", fmt.Errorf("unsupported audio extension: %s", extension)
	}
}

// createScoringRequest membentuk multipart request untuk Pronunciada.
func createScoringRequest(
	audio io.Reader,
	audioKey string,
	referenceText string,
) (*bytes.Buffer, string, error) {
	extension := strings.ToLower(path.Ext(audioKey))

	contentType, err := getAudioContentType(extension)
	if err != nil {
		return nil, "", err
	}

	var requestBody bytes.Buffer
	writer := multipart.NewWriter(&requestBody)

	if err := writer.WriteField("text", referenceText); err != nil {
		return nil, "", err
	}

	if err := writer.WriteField("lang", "ja"); err != nil {
		return nil, "", err
	}

	fileHeader := make(textproto.MIMEHeader)
	fileHeader.Set(
		"Content-Disposition",
		mime.FormatMediaType(
			"form-data",
			map[string]string{
				"name":     "audio",
				"filename": "recording" + extension,
			},
		),
	)
	fileHeader.Set("Content-Type", contentType)

	audioPart, err := writer.CreatePart(fileHeader)
	if err != nil {
		return nil, "", err
	}

	written, err := io.Copy(
		audioPart,
		io.LimitReader(audio, storage.MaxAudioSize+1),
	)
	if err != nil {
		return nil, "", err
	}

	if written == 0 {
		return nil, "", fmt.Errorf("audio file is empty")
	}

	if written > storage.MaxAudioSize {
		return nil, "", storage.ErrAudioTooLarge
	}

	if err := writer.Close(); err != nil {
		return nil, "", err
	}

	return &requestBody, writer.FormDataContentType(), nil
}

// decodeUnitScore membaca satu skor Pronunciada dengan rentang 0 sampai 1.
func decodeUnitScore(
	raw json.RawMessage,
	fieldName string,
) (float64, error) {
	if len(raw) == 0 || strings.TrimSpace(string(raw)) == "null" {
		return 0, fmt.Errorf("Pronunciada %s score is missing", fieldName)
	}

	var value float64
	if err := json.Unmarshal(raw, &value); err != nil {
		return 0, fmt.Errorf(
			"decode Pronunciada %s score: %w",
			fieldName,
			err,
		)
	}

	if math.IsNaN(value) ||
		math.IsInf(value, 0) ||
		value < 0 ||
		value > 1 {
		return 0, fmt.Errorf(
			"Pronunciada %s score is outside the expected 0..1 range",
			fieldName,
		)
	}

	return value, nil
}

// buildFeedback menormalkan skor utama dan dimensi untuk API,
// sambil tetap mempertahankan respons asli untuk detail kata dan bunyi.
func buildFeedback(
	responseBody []byte,
) (float64, json.RawMessage, error) {
	var engineResponse pronunciadaHTTPResponse
	if err := json.Unmarshal(responseBody, &engineResponse); err != nil {
		return 0, nil, fmt.Errorf("decode Pronunciada response: %w", err)
	}

	var total *float64

	if rawTotal, ok := engineResponse.Scores["total"]; ok {
		value, err := decodeUnitScore(rawTotal, "total")
		if err != nil {
			return 0, nil, err
		}
		total = &value
	}

	// API native Pronunciada menggunakan prob.
	// scores.total tetap didukung untuk kompatibilitas respons yang sudah dipakai.
	if engineResponse.Prob != nil {
		value := *engineResponse.Prob

		if math.IsNaN(value) ||
			math.IsInf(value, 0) ||
			value < 0 ||
			value > 1 {
			return 0, nil, fmt.Errorf(
				"Pronunciada overall score is outside the expected 0..1 range",
			)
		}

		if total == nil {
			total = &value
		} else if math.Abs(*total-value) > 0.01 {
			return 0, nil, fmt.Errorf(
				"Pronunciada returned conflicting overall score fields",
			)
		}
	}

	if total == nil {
		return 0, nil, fmt.Errorf(
			"Pronunciada overall score is missing (expected prob or scores.total)",
		)
	}

	// Skor utama dan dimensi dikirim ke frontend dalam skala 0-100.
	normalizedScores := map[string]float64{
		"total": *total * 100,
	}

	prosodicScore := engineResponse.Prosodic
	if prosodicScore == nil {
		prosodicScore = engineResponse.Prosody
	}

	optionalScores := map[string]*float64{
		"accuracy":     engineResponse.Accuracy,
		"fluency":      engineResponse.Fluency,
		"prosodic":     prosodicScore,
		"completeness": engineResponse.Completeness,
	}

	for name, value := range optionalScores {
		if value == nil {
			continue
		}

		if math.IsNaN(*value) ||
			math.IsInf(*value, 0) ||
			*value < 0 ||
			*value > 1 {
			return 0, nil, fmt.Errorf(
				"Pronunciada %s score is outside the expected 0..1 range",
				name,
			)
		}

		normalizedScores[name] = *value * 100
	}

	// Beberapa respons mengirim dimensi di dalam object scores.
	for name, raw := range engineResponse.Scores {
		if name == "total" {
			continue
		}

		if name == "prosody" {
			name = "prosodic"
		}

		if name != "accuracy" &&
			name != "fluency" &&
			name != "prosodic" &&
			name != "completeness" {
			continue
		}

		if _, exists := normalizedScores[name]; exists {
			continue
		}

		if strings.TrimSpace(string(raw)) == "null" {
			continue
		}

		value, err := decodeUnitScore(raw, name)
		if err != nil {
			return 0, nil, err
		}

		normalizedScores[name] = value * 100
	}

	var audioWarnings json.RawMessage
	if len(engineResponse.Warnings) > 0 &&
		strings.TrimSpace(string(engineResponse.Warnings)) != "null" {
		audioWarnings = append(
			json.RawMessage(nil),
			engineResponse.Warnings...,
		)
	}

	feedback := pronunciationFeedback{
		Provider:               "pronunciada",
		ScoreScale:             "0-100",
		EngineDetailScoreScale: "0-1",
		ScoreInterpretation: "Skor keseluruhan adalah estimasi penerimaan " +
			"pelafalan oleh penilai manusia; bukan persentase fonem yang benar.",
		Scores:        normalizedScores,
		AudioWarnings: audioWarnings,
		Limitations: []string{
			"Akurasi pitch accent leksikal bahasa Jepang tidak dilaporkan " +
				"sebagai skor terpisah oleh integrasi ini.",
		},
		EngineResponse: json.RawMessage(
			append([]byte(nil), responseBody...),
		),
	}

	feedbackJSON, err := json.Marshal(feedback)
	if err != nil {
		return 0, nil, fmt.Errorf(
			"encode normalized pronunciation feedback: %w",
			err,
		)
	}

	return *total * 100, feedbackJSON, nil
}

// Process mengirim audio dan teks referensi ke Pronunciada untuk dinilai.
func (p *PronunciadaProcessor) Process(
	ctx context.Context,
	assessment *model.SpeechAssessment,
	audio io.Reader,
) (model.AssessmentResult, error) {
	if assessment == nil {
		return model.AssessmentResult{}, fmt.Errorf("assessment is required")
	}

	if audio == nil {
		return model.AssessmentResult{}, fmt.Errorf("audio reader is required")
	}

	if strings.TrimSpace(assessment.ExerciseID) == "" {
		return model.AssessmentResult{}, fmt.Errorf(
			"assessment exercise ID is required",
		)
	}

	referenceText, err := p.getReferenceText(ctx, assessment.ExerciseID)
	if err != nil {
		return model.AssessmentResult{}, err
	}

	requestBody, contentType, err := createScoringRequest(
		audio,
		assessment.AudioKey,
		referenceText,
	)
	if err != nil {
		return model.AssessmentResult{}, fmt.Errorf(
			"prepare scoring request: %w",
			err,
		)
	}

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		p.pronunciadaURL+"/v1/score",
		requestBody,
	)
	if err != nil {
		return model.AssessmentResult{}, err
	}

	request.Header.Set("Content-Type", contentType)
	request.Header.Set("Accept", "application/json")

	response, err := p.httpClient.Do(request)
	if err != nil {
		return model.AssessmentResult{}, fmt.Errorf(
			"request Pronunciada: %w",
			err,
		)
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(
		io.LimitReader(response.Body, maxPronunciadaResponseSize+1),
	)
	if err != nil {
		return model.AssessmentResult{}, fmt.Errorf(
			"read Pronunciada response: %w",
			err,
		)
	}

	if int64(len(responseBody)) > maxPronunciadaResponseSize {
		return model.AssessmentResult{}, fmt.Errorf(
			"Pronunciada response is too large",
		)
	}

	if response.StatusCode != http.StatusOK {
		return model.AssessmentResult{}, fmt.Errorf(
			"Pronunciada returned HTTP %d: %s",
			response.StatusCode,
			strings.TrimSpace(string(responseBody)),
		)
	}

	totalScore, feedback, err := buildFeedback(responseBody)
	if err != nil {
		return model.AssessmentResult{}, err
	}

	return model.AssessmentResult{
		// Pronunciada bukan ASR, sehingga transkrip tidak boleh direkayasa.
		RecognizedText:     "",
		PronunciationScore: totalScore,
		Feedback:           feedback,
	}, nil
}