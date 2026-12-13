package processor

import (
	"context"
	"errors"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/model"
)

var ErrNotConfigured = errors.New(
	"speech assessment processor is not configured",
)

// UnavailableProcessor menjadi placeholder sebelum engine penilaian dipasang.
type UnavailableProcessor struct{}

// Process menolak pemrosesan karena engine penilaian belum tersedia.
func (p UnavailableProcessor) Process(
	_ context.Context,
	_ *model.SpeechAssessment,
) (model.AssessmentResult, error) {
	return model.AssessmentResult{}, ErrNotConfigured
}
