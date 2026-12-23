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

type ExerciseRepository struct {
	db *pgxpool.Pool
}

func NewExerciseRepository(
	db *pgxpool.Pool,
) *ExerciseRepository {
	return &ExerciseRepository{db: db}
}

type rowScanner interface {
	Scan(dest ...any) error
}

// Konten hanya ditampilkan jika pasangan Jepang–Indonesia berasal dari
// sumber yang cocok dan terjemahannya berstatus direct serta reviewed.
const exerciseFromWhere = `
	FROM exercises e
	JOIN exercise_translations t
	  ON t.exercise_id = e.id
	 AND t.language_code = 'id'
	 AND t.is_direct = TRUE
	 AND t.is_reviewed = TRUE
	 AND (
	      (
	          e.source_provider IS NULL
	          AND t.source_provider IS NULL
	      )
	      OR (
	          e.source_provider = t.source_provider
	          AND e.source_sentence_id = t.source_sentence_id
	      )
	 )
	WHERE e.is_active = TRUE
	  AND e.content_reviewed = TRUE
`

const exerciseSelectQuery = `
	SELECT
	    e.id::text,
	    e.lesson_id::text,
	    e.sentence_ja,
	    COALESCE(e.reading_kana, ''),
	    COALESCE(e.romaji, ''),
	    t.translation_text,
	    COALESCE(e.reference_audio_key, ''),
	    COALESCE(e.source_provider, ''),
	    e.source_sentence_id,
	    COALESCE(e.source_author, ''),
	    COALESCE(e.source_license, ''),
	    COALESCE(e.source_url, ''),
	    COALESCE(e.reading_source, ''),
	    COALESCE(e.reading_author, ''),
	    e.reading_reviewed,
	    COALESCE(t.source_provider, ''),
	    t.source_sentence_id,
	    COALESCE(t.source_author, ''),
	    COALESCE(t.source_license, ''),
	    COALESCE(t.source_url, ''),
	    t.is_direct
` + exerciseFromWhere

func scanExercise(
	row rowScanner,
) (model.Exercise, error) {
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
		return model.Exercise{}, fmt.Errorf(
			"scan exercise: %w",
			err,
		)
	}

	if sourceProvider != "" {
		exercise.Source = &model.ContentSource{
			Provider: sourceProvider,
			Author:   sourceAuthor,
			License:  sourceLicense,
			URL:      sourceURL,
		}

		if sourceSentenceID.Valid {
			id := sourceSentenceID.Int64
			exercise.Source.SentenceID = &id
		}
	}

	if translationProvider != "" {
		exercise.TranslationSource = &model.ContentSource{
			Provider: translationProvider,
			Author:   translationAuthor,
			License:  translationLicense,
			URL:      translationURL,
			IsDirect: translationIsDirect,
		}

		if translationSentenceID.Valid {
			id := translationSentenceID.Int64
			exercise.TranslationSource.SentenceID = &id
		}
	}

	return exercise, nil
}

func buildExerciseWhere(
	filter model.ExerciseFilter,
) (string, []any) {
	where := exerciseFromWhere + "\n"
	args := make([]any, 0, 1)

	if filter.Search != "" {
		args = append(args, filter.Search)
		position := len(args)

		where += fmt.Sprintf(`
			AND (
			    strpos(lower(e.sentence_ja), lower($%d)) > 0
			    OR strpos(
			        lower(COALESCE(e.reading_kana, '')),
			        lower($%d)
			    ) > 0
			    OR strpos(
			        lower(COALESCE(e.romaji, '')),
			        lower($%d)
			    ) > 0
			    OR strpos(
			        lower(t.translation_text),
			        lower($%d)
			    ) > 0
			)
		`, position, position, position, position)
	}

	return where, args
}

func (r *ExerciseRepository) List(
	ctx context.Context,
	filter model.ExerciseFilter,
) ([]model.Exercise, int, error) {
	where, args := buildExerciseWhere(filter)

	// Total digunakan frontend untuk menghitung jumlah halaman.
	var total int

	countQuery := "SELECT COUNT(*) " + where

	if err := r.db.QueryRow(
		ctx,
		countQuery,
		args...,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf(
			"count exercises: %w",
			err,
		)
	}

	query := exerciseSelectQuery
	listArgs := append([]any(nil), args...)

	// Filter yang sama digunakan pada query data.
	if filter.Search != "" {
		searchPosition := len(listArgs)

		query += fmt.Sprintf(`
			AND (
			    strpos(lower(e.sentence_ja), lower($%d)) > 0
			    OR strpos(
			        lower(COALESCE(e.reading_kana, '')),
			        lower($%d)
			    ) > 0
			    OR strpos(
			        lower(COALESCE(e.romaji, '')),
			        lower($%d)
			    ) > 0
			    OR strpos(
			        lower(t.translation_text),
			        lower($%d)
			    ) > 0
			)
		`,
			searchPosition,
			searchPosition,
			searchPosition,
			searchPosition,
		)
	}

	userIDPosition := len(listArgs) + 1
	listArgs = append(listArgs, filter.UserID)

	limitPosition := len(listArgs) + 1
	listArgs = append(listArgs, filter.Limit)

	offsetPosition := len(listArgs) + 1
	listArgs = append(listArgs, filter.Offset)

	query += fmt.Sprintf(`
		ORDER BY
		    CASE
		        WHEN $%d = '' THEN 0
		        WHEN EXISTS (
		            SELECT 1
		            FROM practice_sessions ps
		            WHERE ps.user_id = $%d
		              AND ps.exercise_id = e.id
		              AND ps.status = 'completed'
		        ) THEN 1
		        ELSE 0
		    END ASC,
		    e.created_at DESC,
		    COALESCE(e.source_sentence_id, 0) DESC,
		    e.id DESC
		LIMIT $%d
		OFFSET $%d
	`,
		userIDPosition,
		userIDPosition,
		limitPosition,
		offsetPosition,
	)

	rows, err := r.db.Query(
		ctx,
		query,
		listArgs...,
	)

	if err != nil {
		return nil, 0, fmt.Errorf(
			"list exercises: %w",
			err,
		)
	}

	defer rows.Close()

	exercises := make(
		[]model.Exercise,
		0,
		filter.Limit,
	)

	for rows.Next() {
		exercise, scanErr := scanExercise(rows)

		if scanErr != nil {
			return nil, 0, scanErr
		}

		exercises = append(exercises, exercise)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf(
			"iterate exercises: %w",
			err,
		)
	}

	return exercises, total, nil
}

func (r *ExerciseRepository) GetByID(
	ctx context.Context,
	id string,
) (model.Exercise, error) {
	query := exerciseSelectQuery + `
		AND e.id::text = $1
		LIMIT 1
	`

	exercise, err := scanExercise(
		r.db.QueryRow(ctx, query, id),
	)

	if err != nil {
		return model.Exercise{}, fmt.Errorf(
			"get exercise by ID: %w",
			err,
		)
	}

	return exercise, nil
}

func (r *ExerciseRepository) GetRandom(
	ctx context.Context,
) (model.Exercise, error) {
	query := exerciseSelectQuery + `
		ORDER BY RANDOM()
		LIMIT 1
	`

	exercise, err := scanExercise(
		r.db.QueryRow(ctx, query),
	)

	if err != nil {
		return model.Exercise{}, fmt.Errorf(
			"get random exercise: %w",
			err,
		)
	}

	return exercise, nil
}

var _ repository.ExerciseRepository = (*ExerciseRepository)(nil)
