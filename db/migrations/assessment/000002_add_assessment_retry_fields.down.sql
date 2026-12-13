DROP INDEX IF EXISTS idx_speech_assessments_queue;

ALTER TABLE speech_assessments
DROP CONSTRAINT IF EXISTS speech_assessments_attempt_count_check;

ALTER TABLE speech_assessments
DROP COLUMN IF EXISTS next_attempt_at;

ALTER TABLE speech_assessments
DROP COLUMN IF EXISTS attempt_count;