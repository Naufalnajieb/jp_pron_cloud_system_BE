package processor

import (
	"context"
	"io"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/assessment/model"
)

// Processor mendefinisikan komponen untuk menganalisis audio pelafalan.
type Processor interface {
	Process(
		ctx context.Context,
		assessment *model.SpeechAssessment,
		audio io.Reader,
	) (model.AssessmentResult, error)
}
