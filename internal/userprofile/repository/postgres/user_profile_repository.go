package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/userprofile/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserProfileRepository struct {
	db *pgxpool.Pool
}

func NewUserProfileRepository(
	db *pgxpool.Pool,
) *UserProfileRepository {
	return &UserProfileRepository{db: db}
}

func (r *UserProfileRepository) GetOrCreate(
	ctx context.Context,
	userID string,
	fallbackName string,
) (*model.UserProfile, error) {
	const query = `
		INSERT INTO user_profiles (
			user_id,
			display_name
		)
		VALUES ($1, $2)
		ON CONFLICT (user_id) DO NOTHING
		RETURNING
			user_id,
			display_name,
			daily_goal_minutes,
			created_at,
			updated_at
	`

	profile := &model.UserProfile{}

	err := r.db.QueryRow(
		ctx,
		query,
		userID,
		fallbackName,
	).Scan(
		&profile.UserID,
		&profile.DisplayName,
		&profile.DailyGoalMinutes,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)

	if err == nil {
		return profile, nil
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf(
			"create user profile: %w",
			err,
		)
	}

	const selectQuery = `
		SELECT
			user_id,
			display_name,
			daily_goal_minutes,
			created_at,
			updated_at
		FROM user_profiles
		WHERE user_id = $1
	`

	err = r.db.QueryRow(
		ctx,
		selectQuery,
		userID,
	).Scan(
		&profile.UserID,
		&profile.DisplayName,
		&profile.DailyGoalMinutes,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"get user profile: %w",
			err,
		)
	}

	return profile, nil
}

func (r *UserProfileRepository) Update(
	ctx context.Context,
	userID string,
	input model.UpdateProfileInput,
) (*model.UserProfile, error) {
	const query = `
		UPDATE user_profiles
		SET
			display_name = $2,
			daily_goal_minutes = $3,
			updated_at = NOW()
		WHERE user_id = $1
		RETURNING
			user_id,
			display_name,
			daily_goal_minutes,
			created_at,
			updated_at
	`

	profile := &model.UserProfile{}

	err := r.db.QueryRow(
		ctx,
		query,
		userID,
		input.DisplayName,
		input.DailyGoalMinutes,
	).Scan(
		&profile.UserID,
		&profile.DisplayName,
		&profile.DailyGoalMinutes,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"update user profile: %w",
			err,
		)
	}

	return profile, nil
}