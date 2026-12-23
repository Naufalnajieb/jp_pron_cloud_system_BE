-- Accelerate the Learning Service query that moves completed exercises to the end.
CREATE INDEX IF NOT EXISTS idx_practice_sessions_completed_user_exercise
ON practice_sessions (user_id, exercise_id)
WHERE status = 'completed' AND user_id IS NOT NULL;
