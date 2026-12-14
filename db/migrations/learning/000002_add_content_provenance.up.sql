ALTER TABLE exercises
ADD COLUMN IF NOT EXISTS source_provider VARCHAR(40);

ALTER TABLE exercises
ADD COLUMN IF NOT EXISTS source_sentence_id BIGINT;

ALTER TABLE exercises
ADD COLUMN IF NOT EXISTS source_author VARCHAR(150);

ALTER TABLE exercises
ADD COLUMN IF NOT EXISTS source_license VARCHAR(100);

ALTER TABLE exercises
ADD COLUMN IF NOT EXISTS source_url TEXT;

ALTER TABLE exercises
ADD COLUMN IF NOT EXISTS reading_source VARCHAR(50) NOT NULL DEFAULT 'manual';

ALTER TABLE exercises
ADD COLUMN IF NOT EXISTS reading_author VARCHAR(150);

ALTER TABLE exercises
ADD COLUMN IF NOT EXISTS reading_reviewed BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE exercise_translations
ADD COLUMN IF NOT EXISTS source_provider VARCHAR(40);

ALTER TABLE exercise_translations
ADD COLUMN IF NOT EXISTS source_sentence_id BIGINT;

ALTER TABLE exercise_translations
ADD COLUMN IF NOT EXISTS source_author VARCHAR(150);

ALTER TABLE exercise_translations
ADD COLUMN IF NOT EXISTS source_license VARCHAR(100);

ALTER TABLE exercise_translations
ADD COLUMN IF NOT EXISTS source_url TEXT;

ALTER TABLE exercise_translations
ADD COLUMN IF NOT EXISTS is_direct BOOLEAN NOT NULL DEFAULT TRUE;

ALTER TABLE exercise_translations
ADD COLUMN IF NOT EXISTS is_reviewed BOOLEAN NOT NULL DEFAULT FALSE;

-- Materi lama tetap aktif karena merupakan seed proyek yang sudah diperiksa.
UPDATE exercises
SET reading_source = 'project_seed',
    reading_reviewed = TRUE
WHERE source_provider IS NULL;

UPDATE exercise_translations
SET is_reviewed = TRUE
WHERE source_provider IS NULL;

-- Mencegah satu kalimat sumber Tatoeba diimpor berulang.
CREATE UNIQUE INDEX IF NOT EXISTS idx_exercises_tatoeba_source
ON exercises (source_provider, source_sentence_id)
WHERE source_provider IS NOT NULL
  AND source_sentence_id IS NOT NULL;