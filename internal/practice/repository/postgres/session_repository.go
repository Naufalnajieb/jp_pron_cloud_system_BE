package postgres

import (
    "context"
    "errors"

    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/practice/model"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgtype"
    "github.com/jackc/pgx/v5/pgxpool"
)

// SessionRepository menyimpan koneksi database untuk operasi sesi latihan.
type SessionRepository struct {
    db *pgxpool.Pool
}

// NewSessionRepository membuat repository baru menggunakan koneksi PostgreSQL.
func NewSessionRepository(db *pgxpool.Pool) *SessionRepository {
    return &SessionRepository{
        db: db,
    }
}

// scanPracticeSession mengubah satu baris hasil query menjadi model sesi latihan.
func scanPracticeSession(row pgx.Row) (*model.PracticeSession, error) {
    var session model.PracticeSession
    var userID pgtype.Text
    var completedAt pgtype.Timestamptz

    err := row.Scan(
        &session.ID,
        &userID,
        &session.ExerciseID,
        &session.Status,
        &session.StartedAt,
        &completedAt,
        &session.CreatedAt,
        &session.UpdatedAt,
    )
    if err != nil {
        return nil, err
    }

    if userID.Valid {
        session.UserID = &userID.String
    }

    if completedAt.Valid {
        session.CompletedAt = &completedAt.Time
    }

    return &session, nil
}

// Create menyimpan sesi latihan baru ke database.
func (r *SessionRepository) Create(
    ctx context.Context,
    userID *string,
    exerciseID string,
) (*model.PracticeSession, error) {
    const query = `
        INSERT INTO practice_sessions (
            user_id,
            exercise_id
        )
        VALUES ($1, $2)
        RETURNING
            id,
            user_id,
            exercise_id,
            status,
            started_at,
            completed_at,
            created_at,
            updated_at
    `

    return scanPracticeSession(r.db.QueryRow(ctx, query, userID, exerciseID))
}

// GetByID mengambil detail sesi berdasarkan ID.
func (r *SessionRepository) GetByID(
    ctx context.Context,
    id string,
) (*model.PracticeSession, error) {
    const query = `
        SELECT
            id,
            user_id,
            exercise_id,
            status,
            started_at,
            completed_at,
            created_at,
            updated_at
        FROM practice_sessions
        WHERE id = $1
    `

    session, err := scanPracticeSession(r.db.QueryRow(ctx, query, id))
    if errors.Is(err, pgx.ErrNoRows) {
        return nil, model.ErrNotFound
    }

    return session, err
}

// ListByUser mengambil daftar sesi milik pengguna dengan pagination.
func (r *SessionRepository) ListByUser(
    ctx context.Context,
    userID string,
    limit int,
    offset int,
) ([]model.PracticeSession, error) {
    const query = `
        SELECT
            id,
            user_id,
            exercise_id,
            status,
            started_at,
            completed_at,
            created_at,
            updated_at
        FROM practice_sessions
        WHERE user_id = $1
        ORDER BY created_at DESC
        LIMIT $2 OFFSET $3
    `

    rows, err := r.db.Query(ctx, query, userID, limit, offset)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    sessions := make([]model.PracticeSession, 0)

    for rows.Next() {
        session, err := scanPracticeSession(rows)
        if err != nil {
            return nil, err
        }

        sessions = append(sessions, *session)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return sessions, nil
}

// Complete mengubah status sesi yang masih berjalan menjadi completed.
func (r *SessionRepository) Complete(
    ctx context.Context,
    id string,
) (*model.PracticeSession, error) {
    const query = `
        UPDATE practice_sessions
        SET
            status = 'completed',
            completed_at = NOW(),
            updated_at = NOW()
        WHERE id = $1
            AND status = 'in_progress'
        RETURNING
            id,
            user_id,
            exercise_id,
            status,
            started_at,
            completed_at,
            created_at,
            updated_at
    `

    session, err := scanPracticeSession(r.db.QueryRow(ctx, query, id))
    if !errors.Is(err, pgx.ErrNoRows) {
        return session, err
    }

    existingSession, lookupErr := r.GetByID(ctx, id)
    if lookupErr != nil {
        return nil, lookupErr
    }

    if existingSession.Status != model.StatusInProgress {
        return nil, model.ErrInvalidStatus
    }

    return nil, model.ErrInvalidStatus
}