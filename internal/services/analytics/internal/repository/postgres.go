package repository

import (
	"context"
	"database/sql"
	"time"

	"gitlab.crja72.ru/16-go/poll-platform/internal/services/analytics/internal/domain/entity"
	"go.uber.org/zap"
)

type AnalyticsRepository interface {
	RecordSessionStart(ctx context.Context, event *entity.AnalyticsEvent) error
	RecordQuestionTiming(ctx context.Context, sessionID, questionID string, durationMs int64) error
	RecordSessionCompletion(ctx context.Context, sessionID string) error
	GetPollStats(ctx context.Context, pollID string) (*entity.PollAnalyticsStats, error)
	IncrementDeviceCount(ctx context.Context, pollID, deviceType string) error
	IncrementCountryCount(ctx context.Context, pollID, country string) error
	CreateTable(ctx context.Context) error
}

type analyticsRepository struct {
	DB     *sql.DB
	store  *AnalyticsStore
	logger *zap.Logger
}

func NewAnalyticsRepository(DB *sql.DB, store *AnalyticsStore, logger *zap.Logger) AnalyticsRepository {
	return &analyticsRepository{
		DB:     DB,
		store:  store,
		logger: logger,
	}
}

func (ar *analyticsRepository) CreateTable(ctx context.Context) error {
	query := `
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
`
	_, err := ar.DB.ExecContext(ctx, query)
	return err
}

func (ar *analyticsRepository) RecordSessionStart(ctx context.Context, event *entity.AnalyticsEvent) error {
	err := ar.store.RecordSessionStart(ctx, event.PollID, event.SessionID, event.UserID, event.Metadata["user_agent"].(string), event.Metadata["ip_address"].(string))
	if err != nil {
		ar.logger.Error("failed to record session in redis", zap.Error(err))
	}

	query := `
        INSERT INTO analytics_sessions (session_id, poll_id, user_id, started_at, user_agent, ip_address)
        VALUES ($1, $2, $3, $4, $5, $6)
        ON CONFLICT (session_id) DO NOTHING
    `
	_, err = ar.DB.ExecContext(ctx, query,
		event.SessionID, event.PollID, event.UserID, event.Timestamp,
		event.Metadata["user_agent"], event.Metadata["ip_address"],
	)
	if err != nil {
		ar.logger.Error("failed to record session in postgres", zap.Error(err))
		return err
	}

	ar.logger.Debug("session recorded", zap.String("session_id", event.SessionID))
	return nil
}

func (ar *analyticsRepository) RecordQuestionTiming(ctx context.Context, sessionID, questionID string, durationMs int64) error {
	err := ar.store.RecordQuestionTiming(ctx, sessionID, questionID, durationMs)
	if err != nil {
		ar.logger.Error("failed to record question timing", zap.Error(err))
	}

	query := `
        INSERT INTO analytics_timings (session_id, question_id, duration_ms, recorded_at)
        VALUES ($1, $2, $3, NOW())
    `
	_, err = ar.DB.ExecContext(ctx, query, sessionID, questionID, durationMs)
	if err != nil {
		ar.logger.Error("failed to persist timing to postgres", zap.Error(err))
	}

	return nil
}

func (ar *analyticsRepository) RecordSessionCompletion(ctx context.Context, sessionID string) error {
	query := `
        UPDATE analytics_sessions
        SET completed_at = NOW()
        WHERE session_id = $1
    `
	_, err := ar.DB.ExecContext(ctx, query, sessionID)
	if err != nil {
		ar.logger.Error("failed to record completion", zap.Error(err))
		return err
	}

	ar.logger.Debug("session completed", zap.String("session_id", sessionID))
	return nil
}

func (ar *analyticsRepository) GetPollStats(ctx context.Context, pollID string) (*entity.PollAnalyticsStats, error) {
	stats := &entity.PollAnalyticsStats{
		PollID:              pollID,
		DeviceDistribution:  make(map[string]int64),
		OSDistribution:      make(map[string]int64),
		BrowserDistribution: make(map[string]int64),
		GeographicData:      make(map[string]int64),
		TimeByQuestion:      make(map[string]int64),
	}

	query := `
        SELECT
            COUNT(DISTINCT session_id),
            COUNT(DISTINCT CASE WHEN completed_at IS NOT NULL THEN session_id END),
            COUNT(DISTINCT CASE WHEN completed_at IS NULL THEN session_id END)
        FROM analytics_sessions
        WHERE poll_id = $1
    `
	err := ar.DB.QueryRowContext(ctx, query, pollID).Scan(
		&stats.TotalSessions,
		&stats.CompletedSessions,
		&stats.AbandonedSessions,
	)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}

	stats.LastUpdated = time.Now()
	return stats, nil
}

func (ar *analyticsRepository) IncrementDeviceCount(ctx context.Context, pollID, deviceType string) error {
	return ar.store.IncrementDeviceCount(ctx, pollID, deviceType)
}

func (ar *analyticsRepository) IncrementCountryCount(ctx context.Context, pollID, country string) error {
	return ar.store.IncrementCountryCount(ctx, pollID, country)
}
