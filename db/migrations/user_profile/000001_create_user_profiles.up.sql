CREATE TABLE IF NOT EXISTS user_profiles (
    user_id TEXT PRIMARY KEY,
    display_name VARCHAR(80) NOT NULL,
    jlpt_level VARCHAR(2) NOT NULL DEFAULT 'N5'
        CHECK (jlpt_level IN ('N5', 'N4', 'N3', 'N2', 'N1')),
    daily_goal_minutes SMALLINT NOT NULL DEFAULT 15
        CHECK (daily_goal_minutes BETWEEN 5 AND 180),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_user_profiles_updated_at
ON user_profiles (updated_at DESC);