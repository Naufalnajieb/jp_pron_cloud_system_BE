package model

import "time"

type UserProfile struct {
	UserID    string `json:"user_id"`
	DisplayName   string `json:"display_name"`
	DailyGoalMinutes int    `json:"daily_goal_minutes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UpdateProfileInput struct {
	DisplayName   string `json:"display_name"`
	DailyGoalMinutes int `json:"daily_goal_minutes"`
}