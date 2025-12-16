package test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/analytics/internal/domain/entity"
	"gitlab.crja72.ru/16-go/poll-platform/pkg/redis"

	"gitlab.crja72.ru/16-go/poll-platform/internal/services/analytics/internal/repository"
	"go.uber.org/zap"
)

func TestRecordSessionStart(t *testing.T) {
	ctx := context.Background()
	logger := zap.NewNop()

	redisConfig := &redis.Config{
		Host:     "localhost",
		Port:     6379,
		PoolSize: 10,
	}

	redisClient, err := redis.NewClient(ctx, redisConfig, logger)
	assert.NoError(t, err)
	defer redisClient.Close()

	analyticsStore := repository.NewAnalyticsStore(redisClient, logger)

	event := &entity.AnalyticsEvent{
		SessionID: "session-123",
		PollID:    "poll-456",
		UserID:    "user-789",
		Metadata: map[string]interface{}{
			"user_agent": "Mozilla/5.0",
			"ip_address": "192.168.1.1",
		},
		// Timestamp: time.Now(),
	}

	err = analyticsStore.RecordSessionStart(ctx, event.PollID, event.SessionID, event.UserID,
		event.Metadata["user_agent"].(string), event.Metadata["ip_address"].(string))
	assert.NoError(t, err)

	sessionKey := "analytics:session:session-123:meta"
	data, err := redisClient.Get(ctx, sessionKey)
	assert.NoError(t, err)
	assert.NotEmpty(t, data)
}

func TestRecordQuestionTiming(t *testing.T) {
	ctx := context.Background()
	logger := zap.NewNop()

	redisConfig := &redis.Config{
		Host:     "localhost",
		Port:     6379,
		PoolSize: 10,
	}

	redisClient, err := redis.NewClient(ctx, redisConfig, logger)
	assert.NoError(t, err)
	defer redisClient.Close()

	analyticsStore := repository.NewAnalyticsStore(redisClient, logger)

	err = analyticsStore.RecordQuestionTiming(ctx, "session-123", "question-456", 2500)
	assert.NoError(t, err)
}

func TestIncrementCounts(t *testing.T) {
	ctx := context.Background()
	logger := zap.NewNop()

	redisConfig := &redis.Config{
		Host:     "localhost",
		Port:     6379,
		PoolSize: 10,
	}

	redisClient, err := redis.NewClient(ctx, redisConfig, logger)
	assert.NoError(t, err)
	defer redisClient.Close()

	analyticsStore := repository.NewAnalyticsStore(redisClient, logger)

	err = analyticsStore.IncrementDeviceCount(ctx, "poll-123", "mobile")
	assert.NoError(t, err)

	err = analyticsStore.IncrementCountryCount(ctx, "poll-123", "Russia")
	assert.NoError(t, err)
}
