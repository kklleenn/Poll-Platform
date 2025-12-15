CREATE TABLE IF NOT EXISTS analytics_sessions (
    id BIGSERIAL PRIMARY KEY,
    session_id VARCHAR(255) UNIQUE NOT NULL,
    poll_id VARCHAR(255) NOT NULL,
    user_id VARCHAR(255),
    started_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP,
    user_agent TEXT,
    ip_address VARCHAR(45),
    device_type VARCHAR(50),
    browser VARCHAR(100),
    os VARCHAR(100),
    country VARCHAR(100),
    region VARCHAR(100),
    city VARCHAR(100)
);

CREATE INDEX IF NOT EXISTS idx_analytics_sessions_poll_id ON analytics_sessions(poll_id);
CREATE INDEX IF NOT EXISTS idx_analytics_sessions_user_id ON analytics_sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_analytics_sessions_started_at ON analytics_sessions(started_at);

CREATE TABLE IF NOT EXISTS analytics_timings (
    id BIGSERIAL PRIMARY KEY,
    session_id VARCHAR(255) NOT NULL,
    question_id VARCHAR(255) NOT NULL,
    duration_ms BIGINT,
    recorded_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (session_id) REFERENCES analytics_sessions(session_id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_analytics_timings_session_id ON analytics_timings(session_id);
CREATE INDEX IF NOT EXISTS idx_analytics_timings_question_id ON analytics_timings(question_id);

CREATE TABLE IF NOT EXISTS analytics_stats (
    id BIGSERIAL PRIMARY KEY,
    poll_id VARCHAR(255) UNIQUE NOT NULL,
    total_sessions BIGINT DEFAULT 0,
    completed_sessions BIGINT DEFAULT 0,
    abandoned_sessions BIGINT DEFAULT 0,
    avg_time_per_vote BIGINT,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_analytics_stats_poll_id ON analytics_stats(poll_id);
