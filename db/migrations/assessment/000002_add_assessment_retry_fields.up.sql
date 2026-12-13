ALTER TABLE speech_assessments
ADD COLUMN IF NOT EXISTS attempt_count INTEGER NOT NULL DEFAULT 0;

ALTER TABLE speech_assessments
ADD COLUMN IF NOT EXISTS next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'speech_assessments_attempt_count_check'
          AND conrelid = 'speech_assessments'::regclass
    ) THEN
        ALTER TABLE speech_assessments
        ADD CONSTRAINT speech_assessments_attempt_count_check
        CHECK (attempt_count >= 0);
    END IF;
END
$$;

CREATE INDEX IF NOT EXISTS idx_speech_assessments_queue
ON speech_assessments (status, next_attempt_at, submitted_at);