CREATE TABLE IF NOT EXISTS lessons (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(150) NOT NULL,
    jlpt_level VARCHAR(5) NOT NULL
        CHECK (jlpt_level IN ('N5', 'N4', 'N3', 'N2', 'N1')),
    topic VARCHAR(100) NOT NULL,
    description TEXT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


CREATE TABLE IF NOT EXISTS exercises (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    lesson_id UUID NOT NULL
        REFERENCES lessons(id)
        ON DELETE CASCADE,

    sentence_ja TEXT NOT NULL,
    reading_kana TEXT NOT NULL,
    romaji TEXT NOT NULL,
    reference_audio_key TEXT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


CREATE TABLE IF NOT EXISTS exercise_translations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    exercise_id UUID NOT NULL
        REFERENCES exercises(id)
        ON DELETE CASCADE,

    language_code VARCHAR(5) NOT NULL,
    translation_text TEXT NOT NULL,
    UNIQUE (exercise_id, language_code)
);


CREATE INDEX IF NOT EXISTS idx_lessons_level
ON lessons(jlpt_level);

CREATE INDEX IF NOT EXISTS idx_lessons_topic
ON lessons(topic);

CREATE INDEX IF NOT EXISTS idx_exercises_lesson
ON exercises(lesson_id);

CREATE INDEX IF NOT EXISTS idx_exercises_active
ON exercises(is_active);