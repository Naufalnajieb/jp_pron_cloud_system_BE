package model

import "time"

// UserProfile menyimpan preferensi belajar yang terkait dengan Cognito subject.
type UserProfile struct {
	UserID           string    `json:"user_id"`
	DisplayName      string    `json:"display_name"`
	JLPTLevel        string    `json:"jlpt_level"`
	DailyGoalMinutes int       `json:"daily_goal_minutes"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// UpdateProfileInput hanya berisi data profil yang boleh diubah pengguna.
type UpdateProfileInput struct {
	DisplayName      string `json:"display_name"`
	JLPTLevel        string `json:"jlpt_level"`
	DailyGoalMinutes int    `json:"daily_goal_minutes"`
}