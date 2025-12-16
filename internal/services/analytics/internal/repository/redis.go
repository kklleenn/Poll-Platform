package repository

import (
	"context"
	"fmt"
	"time"

	redis_client "gitlab.crja72.ru/16-go/poll-platform/pkg/redis"
	"go.uber.org/zap"
)

type AnalyticsStore struct {
	client *redis_client.Client
	logger *zap.Logger
}

func NewAnalyticsStore(client *redis_client.Client, logger *zap.Logger) *AnalyticsStore {
	return &AnalyticsStore{
		client: client,
		logger: logger,
	}
}

func (as *AnalyticsStore) RecordSessionStart(ctx context.Context, pollID, sessionID, userID, userAgent, ipAddress string) error {
	sessionKey := fmt.Sprintf("analytics:session:%s:meta", sessionID)

	jsonStr := fmt.Sprintf(`{"poll_id":"%s","user_id":"%s","user_agent":"%s","ip_address":"%s","started_at":%d}`,
		pollID, userID, userAgent, ipAddress, time.Now().Unix())

	err := as.client.Set(ctx, sessionKey, jsonStr, 24*time.Hour)
	if err != nil {
		as.logger.Error("failed to record session start",
			zap.String("session_id", sessionID),
			zap.Error(err),
		)
		return err
	}

	as.logger.Debug("session start recorded", zap.String("session_id", sessionID))
	return nil
}

func (as *AnalyticsStore) RecordQuestionTiming(ctx context.Context, sessionID, questionID string, durationMs int64) error {
	timingKey := fmt.Sprintf("analytics:session:%s:timing", sessionID)

	err := as.client.HSet(ctx, timingKey, questionID, durationMs)
	if err != nil {
		as.logger.Error("failed to record question timing",
			zap.String("session_id", sessionID),
			zap.String("question_id", questionID),
			zap.Error(err),
		)
		return err
	}

	return nil
}

func (as *AnalyticsStore) IncrementDeviceCount(ctx context.Context, pollID, deviceType string) error {
	deviceKey := fmt.Sprintf("analytics:poll:%s:devices", pollID)
	return as.client.HSet(ctx, deviceKey, deviceType, 1)
}

func (as *AnalyticsStore) IncrementOSCount(ctx context.Context, pollID, osName string) error {
	osKey := fmt.Sprintf("analytics:poll:%s:os", pollID)
	return as.client.HSet(ctx, osKey, osName, 1)
}

func (as *AnalyticsStore) IncrementBrowserCount(ctx context.Context, pollID, browserName string) error {
	browserKey := fmt.Sprintf("analytics:poll:%s:browsers", pollID)
	return as.client.HSet(ctx, browserKey, browserName, 1)
}

func (as *AnalyticsStore) IncrementCountryCount(ctx context.Context, pollID, country string) error {
	countryKey := fmt.Sprintf("analytics:poll:%s:countries", pollID)
	if country == "" {
		country = "Unknown"
	}
	return as.client.HSet(ctx, countryKey, country, 1)
}

func (as *AnalyticsStore) IncrementRegionCount(ctx context.Context, pollID, region string) error {
	regionKey := fmt.Sprintf("analytics:poll:%s:regions", pollID)
	if region == "" {
		region = "Unknown"
	}
	return as.client.HSet(ctx, regionKey, region, 1)
}

func (as *AnalyticsStore) IncrementCityCount(ctx context.Context, pollID, city string) error {
	cityKey := fmt.Sprintf("analytics:poll:%s:cities", pollID)
	if city == "" {
		city = "Unknown"
	}
	return as.client.HSet(ctx, cityKey, city, 1)
}
