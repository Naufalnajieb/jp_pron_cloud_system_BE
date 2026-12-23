-- Remove obsolete JLPT and topic classification from active learning content.

DROP INDEX IF EXISTS idx_lessons_level;
DROP INDEX IF EXISTS idx_lessons_topic;

ALTER TABLE lessons
    DROP COLUMN IF EXISTS jlpt_level,
    DROP COLUMN IF EXISTS topic;

-- TALPCo does not provide these fields consistently.
ALTER TABLE exercises
    ALTER COLUMN reading_kana DROP NOT NULL,
    ALTER COLUMN romaji DROP NOT NULL;

-- Remove obsolete classification metadata from the legacy staging table.
-- Preserve the table itself for historical audit.
ALTER TABLE IF EXISTS learning_content_staging
    DROP CONSTRAINT IF EXISTS learning_content_staging_approval_check,
    DROP CONSTRAINT IF EXISTS learning_content_staging_jlpt_check;

DROP INDEX IF EXISTS idx_learning_content_staging_candidate_level;

ALTER TABLE IF EXISTS learning_content_staging
    DROP COLUMN IF EXISTS candidate_jlpt_level,
    DROP COLUMN IF EXISTS jlpt_level_status,
    DROP COLUMN IF EXISTS candidate_level_evidence,
    DROP COLUMN IF EXISTS candidate_topic,
    DROP COLUMN IF EXISTS topic_status,
    DROP COLUMN IF EXISTS candidate_topic_evidence;