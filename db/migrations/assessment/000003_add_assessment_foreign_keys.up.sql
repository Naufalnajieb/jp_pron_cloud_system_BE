DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'speech_assessments_practice_session_id_fkey'
          AND conrelid = 'speech_assessments'::regclass
    ) THEN
        ALTER TABLE speech_assessments
        ADD CONSTRAINT speech_assessments_practice_session_id_fkey
        FOREIGN KEY (practice_session_id)
        REFERENCES practice_sessions(id)
        ON DELETE RESTRICT;
    END IF;

    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'speech_assessments_exercise_id_fkey'
          AND conrelid = 'speech_assessments'::regclass
    ) THEN
        ALTER TABLE speech_assessments
        ADD CONSTRAINT speech_assessments_exercise_id_fkey
        FOREIGN KEY (exercise_id)
        REFERENCES exercises(id)
        ON DELETE RESTRICT;
    END IF;
END
$$;