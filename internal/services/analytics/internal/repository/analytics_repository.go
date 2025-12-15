package repository

import (
	"context"
	"database/sql"
	"time"

	"gitlab.crja72.ru/16-go/poll-platform/internal/services/analytics/internal/domain/entity"
	"gitlab.crja72.ru/16-go/poll-platform/pkg/redis"
	"go.uber.org/zap"
)

type AnalyticsRepository interface {
	RecordSessionStart(ctx context.Context, event *entity.AnalyticsEvent) error
	RecordQuestionTiming(ctx context.Context, sessionID, questionID string, durationMs int64) error
	RecordSessionCompletion(ctx context.Context, sessionID string) error
	GetPollStats(ctx context.Context, pollID string) (*entity.PollAnalyticsStats, error)
	IncrementDeviceCount(ctx context.Context, pollID, deviceType string) error
	IncrementCountryCount(ctx context.Context, pollID, country string) error
}

type analyticsRepository struct {
	db     *sql.DB
	store  *redis.AnalyticsStore
	logger *zap.Logger
}

func NewAnalyticsRepository(db *sql.DB, store *redis.AnalyticsStore, logger *zap.Logger) AnalyticsRepository {
	return &analyticsRepository{
		db:     db,
		store:  store,
		logger: logger,
	}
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
	_, err = ar.db.ExecContext(ctx, query,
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
	_, err = ar.db.ExecContext(ctx, query, sessionID, questionID, durationMs)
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
	_, err := ar.db.ExecContext(ctx, query, sessionID)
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
	err := ar.db.QueryRowContext(ctx, query, pollID).Scan(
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
