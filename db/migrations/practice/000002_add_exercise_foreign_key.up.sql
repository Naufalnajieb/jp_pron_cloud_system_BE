DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'practice_sessions_exercise_id_fkey'
          AND conrelid = 'practice_sessions'::regclass
    ) THEN
        ALTER TABLE practice_sessions
        ADD CONSTRAINT practice_sessions_exercise_id_fkey
        FOREIGN KEY (exercise_id)
        REFERENCES exercises(id)
        ON DELETE RESTRICT
        NOT VALID;
    END IF;
END
$$;

CREATE INDEX IF NOT EXISTS idx_practice_sessions_exercise
ON practice_sessions (exercise_id);