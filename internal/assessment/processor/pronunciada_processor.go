package processor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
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

const maxPronunciadaResponseSize int64 = 5 << 20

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

type pronunciadaScoreResponse struct {
	Scores struct {
		Total *float64 `json:"total"`
	} `json:"scores"`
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

	response, err := p.httpClient.Do(request)
	if err != nil {
		return "", fmt.Errorf("request learning service: %w", err)
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(
		io.LimitReader(response.Body, (1<<20)+1),
	)
	if err != nil {
		return "", err
	}

	if len(responseBody) > 1<<20 {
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
		return model.AssessmentResult{}, fmt.Errorf("prepare scoring request: %w", err)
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

	response, err := p.httpClient.Do(request)
	if err != nil {
		return model.AssessmentResult{}, fmt.Errorf("request Pronunciada: %w", err)
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(
		io.LimitReader(response.Body, maxPronunciadaResponseSize+1),
	)
	if err != nil {
		return model.AssessmentResult{}, err
	}

	if int64(len(responseBody)) > maxPronunciadaResponseSize {
		return model.AssessmentResult{}, fmt.Errorf("Pronunciada response is too large")
	}

	if response.StatusCode != http.StatusOK {
		return model.AssessmentResult{}, fmt.Errorf(
			"Pronunciada returned HTTP %d: %s",
			response.StatusCode,
			strings.TrimSpace(string(responseBody)),
		)
	}

	var scoringResult pronunciadaScoreResponse
	if err := json.Unmarshal(responseBody, &scoringResult); err != nil {
		return model.AssessmentResult{}, fmt.Errorf(
			"decode Pronunciada response: %w",
			err,
		)
	}

	if scoringResult.Scores.Total == nil {
		return model.AssessmentResult{}, fmt.Errorf("Pronunciada total score is missing")
	}

	totalScore := *scoringResult.Scores.Total
	if totalScore < 0 || totalScore > 1 {
		return model.AssessmentResult{}, fmt.Errorf(
			"Pronunciada total score is outside the expected range",
		)
	}

	return model.AssessmentResult{
		RecognizedText:     "",
		PronunciationScore: totalScore * 100,
		Feedback:           json.RawMessage(responseBody),
	}, nil
}
