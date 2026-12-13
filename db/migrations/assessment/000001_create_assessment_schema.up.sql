-- Membuat tabel untuk menyimpan permintaan dan hasil penilaian pelafalan.
CREATE TABLE IF NOT EXISTS speech_assessments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    practice_session_id UUID NOT NULL,
    exercise_id UUID NOT NULL,
    audio_key TEXT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'queued',
    recognized_text TEXT,
    pronunciation_score DOUBLE PRECISION,
    feedback JSONB,
    processing_error TEXT,
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT speech_assessments_status_check
        CHECK (status IN ('queued', 'processing', 'completed', 'failed')),

    CONSTRAINT speech_assessments_score_check
        CHECK (
            pronunciation_score IS NULL
            OR pronunciation_score BETWEEN 0 AND 100
        )
);

-- Mempercepat pencarian penilaian berdasarkan sesi latihan.
CREATE INDEX IF NOT EXISTS idx_speech_assessments_session
ON speech_assessments (practice_session_id, created_at DESC);

-- Mempercepat pengambilan pekerjaan berdasarkan status.
CREATE INDEX IF NOT EXISTS idx_speech_assessments_status
ON speech_assessments (status, created_at);