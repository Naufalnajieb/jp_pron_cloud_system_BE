package postgres

import (
	"context"
	"fmt"

	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/progress/model"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ProgressRepository membaca data progres dari tabel latihan dan assessment.
type ProgressRepository struct {
	db *pgxpool.Pool
}

// NewProgressRepository membuat repository progres menggunakan PostgreSQL.
func NewProgressRepository(db *pgxpool.Pool) *ProgressRepository {
	return &ProgressRepository{
		db: db,
	}
}

// GetSummary menghitung ringkasan sesi dan hasil assessment milik pengguna.
func (r *ProgressRepository) GetSummary(
	ctx context.Context,
	userID string,
) (*model.ProgressSummary, error) {
	const query = `
        SELECT
            $1::text AS user_id,
            COUNT(DISTINCT ps.id) AS total_sessions,
            COUNT(DISTINCT ps.id)
                FILTER (WHERE ps.status = 'completed') AS completed_sessions,
            COUNT(sa.id) AS total_assessments,
            COUNT(sa.id)
                FILTER (WHERE sa.status = 'completed') AS completed_assessments,
            AVG(sa.pronunciation_score)
                FILTER (WHERE sa.status = 'completed') AS average_score,
            MAX(sa.pronunciation_score)
                FILTER (WHERE sa.status = 'completed') AS highest_score,
            MAX(COALESCE(ps.completed_at, ps.started_at)) AS last_practice_at
        FROM practice_sessions ps
        LEFT JOIN speech_assessments sa
            ON sa.practice_session_id = ps.id
        WHERE ps.user_id = $1
    `

	var summary model.ProgressSummary
	var averageScore pgtype.Float8
	var highestScore pgtype.Float8
	var lastPracticeAt pgtype.Timestamptz

	err := r.db.QueryRow(ctx, query, userID).Scan(
		&summary.UserID,
		&summary.TotalSessions,
		&summary.CompletedSessions,
		&summary.TotalAssessments,
		&summary.CompletedAssessments,
		&averageScore,
		&highestScore,
		&lastPracticeAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get progress summary: %w", err)
	}

	if averageScore.Valid {
		summary.AveragePronunciationScore = &averageScore.Float64
	}

	if highestScore.Valid {
		summary.HighestPronunciationScore = &highestScore.Float64
	}

	if lastPracticeAt.Valid {
		summary.LastPracticeAt = &lastPracticeAt.Time
	}

	return &summary, nil
}

// ListScoreHistory mengambil assessment selesai yang memiliki skor.
func (r *ProgressRepository) ListScoreHistory(
	ctx context.Context,
	userID string,
	limit int,
	offset int,
) ([]model.ScoreHistoryItem, error) {
	const query = `
        SELECT
            sa.id,
            sa.practice_session_id,
            sa.exercise_id,
            sa.recognized_text,
            sa.pronunciation_score,
            sa.submitted_at,
            sa.processed_at
        FROM speech_assessments sa
        INNER JOIN practice_sessions ps
            ON ps.id = sa.practice_session_id
        WHERE
            ps.user_id = $1
            AND sa.status = 'completed'
            AND sa.pronunciation_score IS NOT NULL
        ORDER BY
            COALESCE(sa.processed_at, sa.submitted_at) DESC,
            sa.id DESC
        LIMIT $2 OFFSET $3
    `

	rows, err := r.db.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list progress score history: %w", err)
	}
	defer rows.Close()

	items := make([]model.ScoreHistoryItem, 0)

	for rows.Next() {
		var item model.ScoreHistoryItem
		var recognizedText pgtype.Text
		var processedAt pgtype.Timestamptz

		err := rows.Scan(
			&item.ID,
			&item.PracticeSessionID,
			&item.ExerciseID,
			&recognizedText,
			&item.PronunciationScore,
			&item.SubmittedAt,
			&processedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan progress score history: %w", err)
		}

		if recognizedText.Valid {
			item.RecognizedText = &recognizedText.String
		}

		if processedAt.Valid {
			item.ProcessedAt = &processedAt.Time
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate progress score history: %w", err)
	}

	return items, nil
}
