package model

import "time"

// ProgressSummary menyimpan ringkasan aktivitas latihan seorang pengguna.
type ProgressSummary struct {
	UserID                    string     `json:"user_id"`
	TotalSessions             int64      `json:"total_sessions"`
	CompletedSessions         int64      `json:"completed_sessions"`
	TotalAssessments          int64      `json:"total_assessments"`
	CompletedAssessments      int64      `json:"completed_assessments"`
	AveragePronunciationScore *float64   `json:"average_pronunciation_score,omitempty"`
	HighestPronunciationScore *float64   `json:"highest_pronunciation_score,omitempty"`
	LastPracticeAt            *time.Time `json:"last_practice_at,omitempty"`
}

// ScoreHistoryItem menyimpan satu hasil penilaian pelafalan yang selesai.
type ScoreHistoryItem struct {
	ID                 string     `json:"id"`
	PracticeSessionID  string     `json:"practice_session_id"`
	ExerciseID         string     `json:"exercise_id"`
	RecognizedText     *string    `json:"recognized_text,omitempty"`
	PronunciationScore float64    `json:"pronunciation_score"`
	SubmittedAt        time.Time  `json:"submitted_at"`
	ProcessedAt        *time.Time `json:"processed_at,omitempty"`
}

// ScoreHistoryPage membungkus riwayat skor dengan informasi pagination.
type ScoreHistoryPage struct {
	Items  []ScoreHistoryItem `json:"items"`
	Limit  int                `json:"limit"`
	Offset int                `json:"offset"`
}
