DROP INDEX IF EXISTS idx_practice_sessions_exercise;

ALTER TABLE practice_sessions
DROP CONSTRAINT IF EXISTS practice_sessions_exercise_id_fkey;