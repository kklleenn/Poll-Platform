package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	redis_client "gitlab.crja72.ru/16-go/poll-platform/pkg/redis"
	"go.uber.org/zap"
)

type ResultsCache struct {
	client *redis_client.Client
	logger *zap.Logger
}

func NewResultsCache(client *redis_client.Client, logger *zap.Logger) *ResultsCache {
	return &ResultsCache{
		client: client,
		logger: logger,
	}
}

func (rc *ResultsCache) CacheResults(ctx context.Context, pollID string, resultsData interface{}, ttl time.Duration) error {
	key := fmt.Sprintf("results:%s:cached", pollID)

	jsonData, err := json.Marshal(resultsData)
	if err != nil {
		rc.logger.Error("failed to marshal results",
			zap.String("poll_id", pollID),
			zap.Error(err),
		)
		return err
	}

	err = rc.client.Set(ctx, key, string(jsonData), ttl)
	if err != nil {
		rc.logger.Error("failed to cache results",
			zap.String("poll_id", pollID),
			zap.Error(err),
		)
		return err
	}

	rc.logger.Debug("results cached",
		zap.String("poll_id", pollID),
		zap.Duration("ttl", ttl),
	)
	return nil
}

func (rc *ResultsCache) GetCachedResults(ctx context.Context, pollID string) (json.RawMessage, error) {
	key := fmt.Sprintf("results:%s:cached", pollID)

	data, err := rc.client.Get(ctx, key)
	if err != nil {
		rc.logger.Debug("results not in cache",
			zap.String("poll_id", pollID),
		)
		return nil, err
	}

	return json.RawMessage(data), nil
}

func (rc *ResultsCache) InvalidateResults(ctx context.Context, pollID string) error {
	key := fmt.Sprintf("results:%s:cached", pollID)
	err := rc.client.Delete(ctx, key)

	if err != nil {
		rc.logger.Error("failed to invalidate results",
			zap.String("poll_id", pollID),
			zap.Error(err),
		)
		return err
	}

	rc.logger.Debug("results cache invalidated", zap.String("poll_id", pollID))
	return nil
}
