ALTER TABLE speech_assessments
ADD COLUMN attempt_count INTEGER NOT NULL DEFAULT 0;

ALTER TABLE speech_assessments
ADD COLUMN next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

ALTER TABLE speech_assessments
ADD CONSTRAINT speech_assessments_attempt_count_check
CHECK (attempt_count >= 0);

CREATE INDEX idx_speech_assessments_queue
ON speech_assessments (status, next_attempt_at, submitted_at);