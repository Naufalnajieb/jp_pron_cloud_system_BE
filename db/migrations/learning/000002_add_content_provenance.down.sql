DROP INDEX IF EXISTS idx_exercises_tatoeba_source;

ALTER TABLE exercise_translations
DROP COLUMN IF EXISTS is_reviewed,
DROP COLUMN IF EXISTS is_direct,
DROP COLUMN IF EXISTS source_url,
DROP COLUMN IF EXISTS source_license,
DROP COLUMN IF EXISTS source_author,
DROP COLUMN IF EXISTS source_sentence_id,
DROP COLUMN IF EXISTS source_provider;

ALTER TABLE exercises
DROP COLUMN IF EXISTS reading_reviewed,
DROP COLUMN IF EXISTS reading_author,
DROP COLUMN IF EXISTS reading_source,
DROP COLUMN IF EXISTS source_url,
DROP COLUMN IF EXISTS source_license,
DROP COLUMN IF EXISTS source_author,
DROP COLUMN IF EXISTS source_sentence_id,
DROP COLUMN IF EXISTS source_provider;