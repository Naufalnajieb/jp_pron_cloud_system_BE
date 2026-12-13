package postgres

import (
    "context"
    "errors"
    "fmt"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"

    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/learning/model"
	"github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/learning/repository"
)

type ExerciseRepository struct {
    db *pgxpool.Pool
}

func NewExerciseRepository(
    db *pgxpool.Pool,
) *ExerciseRepository {
    return &ExerciseRepository{
        db: db,
    }
}

type rowScanner interface {
    Scan(dest ...any) error
}

const exerciseSelectQuery = `
    SELECT
        e.id::text,
        e.lesson_id::text,
        e.sentence_ja,
        e.reading_kana,
        e.romaji,
        COALESCE(t.translation_text, ''),
        l.jlpt_level,
        l.topic,
        COALESCE(e.reference_audio_key, '')
    FROM exercises e
    JOIN lessons l
        ON l.id = e.lesson_id
    LEFT JOIN exercise_translations t
        ON t.exercise_id = e.id
        AND t.language_code = 'id'
`

func scanExercise(row rowScanner) (model.Exercise, error) {
    var exercise model.Exercise

    err := row.Scan(
        &exercise.ID,
        &exercise.LessonID,
        &exercise.SentenceJA,
        &exercise.ReadingKana,
        &exercise.Romaji,
        &exercise.Translation,
        &exercise.JLPTLevel,
        &exercise.Topic,
        &exercise.ReferenceKey,
    )

    if errors.Is(err, pgx.ErrNoRows) {
        return model.Exercise{}, model.ErrNotFound
    }

    if err != nil {
        return model.Exercise{}, fmt.Errorf(
            "scan exercise: %w", err,
        )
    }

    return exercise, nil
}

func (r *ExerciseRepository) List(
    ctx context.Context,
    filter model.ExerciseFilter,
) ([]model.Exercise, error) {

    query := exerciseSelectQuery +
        " WHERE e.is_active = TRUE"

    args := make([]any, 0, 4)

    if filter.Level != "" {
        args = append(args, filter.Level)
        query += fmt.Sprintf(
            " AND l.jlpt_level = $%d", len(args),
        )
    }

    if filter.Topic != "" {
        args = append(args, filter.Topic)
        query += fmt.Sprintf(
            " AND l.topic = $%d", len(args),
        )
    }

    args = append(args, filter.Limit)
    limitPosition := len(args)

    args = append(args, filter.Offset)
    offsetPosition := len(args)

    query += fmt.Sprintf(
        " ORDER BY e.created_at DESC LIMIT $%d OFFSET $%d",
        limitPosition,
        offsetPosition,
    )

    rows, err := r.db.Query(ctx, query, args...)
    if err != nil {
        return nil, fmt.Errorf("list exercises: %w", err)
    }

    defer rows.Close()

    exercises := make([]model.Exercise, 0)

    for rows.Next() {
        exercise, err := scanExercise(rows)
        if err != nil {
            return nil, err
        }

        exercises = append(exercises, exercise)
    }

    if err := rows.Err(); err != nil {
        return nil, fmt.Errorf("iterate exercises: %w", err)
    }

    return exercises, nil
}

func (r *ExerciseRepository) GetByID(
    ctx context.Context,
    id string,
) (model.Exercise, error) {

    query := exerciseSelectQuery + `
        WHERE e.id::text = $1
        AND e.is_active = TRUE
        LIMIT 1
    `

    exercise, err := scanExercise(r.db.QueryRow(ctx, query, id))
    if err != nil {
        return model.Exercise{}, fmt.Errorf("get exercise by ID: %w", err)
    }

    return exercise, nil
}

func (r *ExerciseRepository) GetRandom(
    ctx context.Context,
    level string,
    topic string,
) (model.Exercise, error) {

    query := exerciseSelectQuery + `
        WHERE e.is_active = TRUE
    `

    args := make([]any, 0, 2)

    if level != "" {
        args = append(args, level)
        query += fmt.Sprintf(" AND l.jlpt_level = $%d", len(args))
    }

    if topic != "" {
        args = append(args, topic)
        query += fmt.Sprintf(" AND l.topic = $%d", len(args))
    }

    query += " ORDER BY RANDOM() LIMIT 1"

    exercise, err := scanExercise(
        r.db.QueryRow(ctx, query, args...),
    )

    if err != nil {
        return model.Exercise{}, fmt.Errorf("get random exercise: %w", err)
    }

    return exercise, nil
}

var _ repository.ExerciseRepository = (*ExerciseRepository)(nil)