package model

import "time"

// SessionStatus menentukan kondisi suatu sesi latihan.
type SessionStatus string

const (
	StatusInProgress SessionStatus = "in_progress"
	StatusCompleted  SessionStatus = "completed"
	StatusAbandoned  SessionStatus = "abandoned"
)

// PracticeSession merepresentasikan satu sesi latihan pengguna.
type PracticeSession struct {
	ID          string        `json:"id"`
	UserID      *string       `json:"user_id,omitempty"`
	ExerciseID  string        `json:"exercise_id"`
	Status      SessionStatus `json:"status"`
	StartedAt   time.Time     `json:"started_at"`
	CompletedAt *time.Time    `json:"completed_at,omitempty"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

// CreateSessionInput berisi data yang dibutuhkan untuk membuat sesi.
type CreateSessionInput struct {
	UserID     *string `json:"user_id,omitempty"`
	ExerciseID string  `json:"exercise_id"`
}
