-- Staging table for TALPCo import and editorial review.
-- Rows in this table are never exposed by Learning Service endpoints.
-- Promotion to lessons/exercises requires a separate, explicit approval step.

CREATE TABLE IF NOT EXISTS learning_content_staging (
    id BIGSERIAL PRIMARY KEY,

    source_provider VARCHAR(40) NOT NULL,
    source_sentence_id BIGINT NOT NULL,

    sentence_ja TEXT NOT NULL,
    tokens_ja JSONB NOT NULL DEFAULT '[]'::jsonb,
    translation_text TEXT NOT NULL,
    tokens_id JSONB NOT NULL DEFAULT '[]'::jsonb,
    token_alignment_jpn_ind TEXT,

    reading_kana_candidate TEXT,
    romaji_candidate TEXT,

    candidate_jlpt_level VARCHAR(5),
    jlpt_level_status VARCHAR(60) NOT NULL DEFAULT 'UNCLASSIFIED_NO_SOURCE_JLPT_LABEL',
    candidate_level_evidence TEXT,

    candidate_topic VARCHAR(100),
    topic_status VARCHAR(60) NOT NULL DEFAULT 'PENDING_HUMAN_REVIEW',
    candidate_topic_evidence TEXT,

    reference_audio_url TEXT,
    source_audio_url TEXT,
    audio_status VARCHAR(80),
    audio_source VARCHAR(120),
    audio_license_status VARCHAR(120),

    source_author TEXT NOT NULL,
    source_license VARCHAR(100) NOT NULL,
    source_url TEXT NOT NULL,

    reading_source VARCHAR(80),
    reading_author TEXT,

    content_reviewed BOOLEAN NOT NULL DEFAULT FALSE,
    reading_reviewed BOOLEAN NOT NULL DEFAULT FALSE,
    translation_reviewed BOOLEAN NOT NULL DEFAULT FALSE,

    review_status VARCHAR(24) NOT NULL DEFAULT 'pending_review'
        CHECK (review_status IN ('pending_review', 'in_review', 'approved', 'rejected')),
    review_notes TEXT,
    reviewed_by TEXT,
    reviewed_at TIMESTAMPTZ,

    imported_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT learning_content_staging_source_unique
        UNIQUE (source_provider, source_sentence_id),

    CONSTRAINT learning_content_staging_jlpt_check
        CHECK (
            candidate_jlpt_level IS NULL
            OR candidate_jlpt_level IN ('N5', 'N4', 'N3', 'N2', 'N1')
        ),

    -- A row cannot be marked approved unless all editorial dimensions
    -- have been reviewed and publication fields are present.
    CONSTRAINT learning_content_staging_approval_check
        CHECK (
            review_status <> 'approved'
            OR (
                content_reviewed = TRUE
                AND reading_reviewed = TRUE
                AND translation_reviewed = TRUE
                AND candidate_jlpt_level IS NOT NULL
                AND NULLIF(BTRIM(candidate_topic), '') IS NOT NULL
                AND NULLIF(BTRIM(reading_kana_candidate), '') IS NOT NULL
                AND NULLIF(BTRIM(romaji_candidate), '') IS NOT NULL
            )
        )
);

CREATE INDEX IF NOT EXISTS idx_learning_content_staging_review_status
    ON learning_content_staging (review_status, source_provider);

CREATE INDEX IF NOT EXISTS idx_learning_content_staging_candidate_level
    ON learning_content_staging (candidate_jlpt_level, review_status);

