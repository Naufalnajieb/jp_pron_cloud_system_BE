-- Membuat tabel untuk menyimpan sesi latihan pengguna.
CREATE TABLE IF NOT EXISTS practice_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id TEXT,
    exercise_id UUID NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'in_progress',
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT practice_sessions_status_check
        CHECK (status IN ('in_progress', 'completed', 'abandoned'))
);

-- Mempercepat pengambilan riwayat sesi berdasarkan pengguna.
CREATE INDEX IF NOT EXISTS idx_practice_sessions_user_created
ON practice_sessions (user_id, created_at DESC);

-- Mempercepat pencarian sesi berdasarkan status.
CREATE INDEX IF NOT EXISTS idx_practice_sessions_status
ON practice_sessions (status);