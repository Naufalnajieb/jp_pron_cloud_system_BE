package postgres

import (
    "context"
    "errors"
    "fmt"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgtype"
    "github.com/jackc/pgx/v5/pgxpool"

    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/learning/model"
    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/learning/repository"
)

// ExerciseRepository mengakses materi latihan melalui PostgreSQL.
type ExerciseRepository struct {
    db *pgxpool.Pool
}

// NewExerciseRepository membuat repository materi latihan.
func NewExerciseRepository(db *pgxpool.Pool) *ExerciseRepository {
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
        t.translation_text,
        l.jlpt_level,
        l.topic,
        COALESCE(e.reference_audio_key, ''),
        COALESCE(e.source_provider, ''),
        e.source_sentence_id,
        COALESCE(e.source_author, ''),
        COALESCE(e.source_license, ''),
        COALESCE(e.source_url, ''),
        COALESCE(e.reading_source, 'manual'),
        COALESCE(e.reading_author, ''),
        e.reading_reviewed,
        COALESCE(t.source_provider, ''),
        t.source_sentence_id,
        COALESCE(t.source_author, ''),
        COALESCE(t.source_license, ''),
        COALESCE(t.source_url, ''),
        t.is_direct
    FROM exercises e
    JOIN lessons l
        ON l.id = e.lesson_id
    JOIN exercise_translations t
        ON t.exercise_id = e.id
        AND t.language_code = 'id'
        AND t.is_direct = TRUE
        AND t.is_reviewed = TRUE
        AND e.content_reviewed = TRUE
`

// scanExercise mengubah satu baris hasil query menjadi model Exercise.
func scanExercise(row rowScanner) (model.Exercise, error) {
    var exercise model.Exercise
    var sourceSentenceID pgtype.Int8
    var translationSentenceID pgtype.Int8

    var sourceProvider string
    var sourceAuthor string
    var sourceLicense string
    var sourceURL string

    var translationProvider string
    var translationAuthor string
    var translationLicense string
    var translationURL string
    var translationIsDirect bool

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
        &sourceProvider,
        &sourceSentenceID,
        &sourceAuthor,
        &sourceLicense,
        &sourceURL,
        &exercise.ReadingSource,
        &exercise.ReadingAuthor,
        &exercise.ReadingReviewed,
        &translationProvider,
        &translationSentenceID,
        &translationAuthor,
        &translationLicense,
        &translationURL,
        &translationIsDirect,
    )

    if errors.Is(err, pgx.ErrNoRows) {
        return model.Exercise{}, model.ErrNotFound
    }

    if err != nil {
        return model.Exercise{}, fmt.Errorf("scan exercise: %w", err)
    }

    if sourceProvider != "" {
        exercise.Source = &model.ContentSource{
            Provider: sourceProvider,
            Author: sourceAuthor,
            License: sourceLicense,
            URL: sourceURL,
        }

        if sourceSentenceID.Valid {
            sentenceID := sourceSentenceID.Int64
            exercise.Source.SentenceID = &sentenceID
        }
    }

    if translationProvider != "" {
        exercise.TranslationSource = &model.ContentSource{
            Provider: translationProvider,
            Author: translationAuthor,
            License: translationLicense,
            URL: translationURL,
            IsDirect: translationIsDirect,
        }

        if translationSentenceID.Valid {
            sentenceID := translationSentenceID.Int64
            exercise.TranslationSource.SentenceID = &sentenceID
        }
    }

    return exercise, nil
}

// List mengambil materi aktif yang kana dan terjemahannya telah ditinjau.
func (r *ExerciseRepository) List(
    ctx context.Context,
    filter model.ExerciseFilter,
) ([]model.Exercise, error) {
    query := exerciseSelectQuery + `
        WHERE e.is_active = TRUE
        AND e.reading_reviewed = TRUE
    `

    args := make([]any, 0, 4)

    if filter.Level != "" {
        args = append(args, filter.Level)
        query += fmt.Sprintf(" AND l.jlpt_level = $%d", len(args))
    }

    if filter.Topic != "" {
        args = append(args, filter.Topic)
        query += fmt.Sprintf(" AND l.topic = $%d", len(args))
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

// GetByID mengambil satu materi berdasarkan ID.
func (r *ExerciseRepository) GetByID(
    ctx context.Context,
    id string,
) (model.Exercise, error) {
    query := exerciseSelectQuery + `
        WHERE e.id::text = $1
        AND e.is_active = TRUE
        AND e.reading_reviewed = TRUE
        LIMIT 1
    `

    exercise, err := scanExercise(r.db.QueryRow(ctx, query, id))
    if err != nil {
        return model.Exercise{}, fmt.Errorf("get exercise by ID: %w", err)
    }

    return exercise, nil
}

// GetRandom mengambil satu materi latihan secara acak.
func (r *ExerciseRepository) GetRandom(
    ctx context.Context,
    level string,
    topic string,
) (model.Exercise, error) {
    query := exerciseSelectQuery + `
        WHERE e.is_active = TRUE
        AND e.reading_reviewed = TRUE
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