-- Menyelaraskan struktur database Learning dengan model dan repository terbaru.
-- Seluruh operasi menggunakan IF NOT EXISTS agar aman untuk database
-- yang sebagian kolomnya sudah tersedia.

ALTER TABLE exercises
    ADD COLUMN IF NOT EXISTS source_provider VARCHAR(40),
    ADD COLUMN IF NOT EXISTS source_sentence_id BIGINT,
    ADD COLUMN IF NOT EXISTS source_author VARCHAR(150),
    ADD COLUMN IF NOT EXISTS source_license VARCHAR(100),
    ADD COLUMN IF NOT EXISTS source_url TEXT,
    ADD COLUMN IF NOT EXISTS reading_source VARCHAR(50) NOT NULL DEFAULT 'manual',
    ADD COLUMN IF NOT EXISTS reading_author VARCHAR(150),
    ADD COLUMN IF NOT EXISTS reading_reviewed BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS content_reviewed BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE exercise_translations
    ADD COLUMN IF NOT EXISTS source_provider VARCHAR(40),
    ADD COLUMN IF NOT EXISTS source_sentence_id BIGINT,
    ADD COLUMN IF NOT EXISTS source_author VARCHAR(150),
    ADD COLUMN IF NOT EXISTS source_license VARCHAR(100),
    ADD COLUMN IF NOT EXISTS source_url TEXT,
    ADD COLUMN IF NOT EXISTS is_direct BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN IF NOT EXISTS is_reviewed BOOLEAN NOT NULL DEFAULT FALSE;

-- Memastikan materi seed proyek yang tidak berasal dari dataset eksternal
-- tetap tersedia untuk pembelajaran.
UPDATE exercises AS e
SET
    reading_source = CASE
        WHEN e.reading_source = 'manual' THEN 'project_seed'
        ELSE e.reading_source
    END,
    reading_reviewed = TRUE,
    content_reviewed = TRUE
WHERE e.source_provider IS NULL
  AND EXISTS (
      SELECT 1
      FROM exercise_translations AS t
      WHERE t.exercise_id = e.id
        AND t.language_code = 'id'
  );

-- Memastikan terjemahan seed lama tetap dapat digunakan.
UPDATE exercise_translations AS t
SET
    is_direct = TRUE,
    is_reviewed = TRUE
FROM exercises AS e
WHERE t.exercise_id = e.id
  AND t.language_code = 'id'
  AND e.source_provider IS NULL;