package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	redis_client "gitlab.crja72.ru/16-go/poll-platform/pkg/redis"
	"go.uber.org/zap"
)

type PollCache struct {
	client *redis_client.Client
	logger *zap.Logger
}

func NewPollCache(client *redis_client.Client, logger *zap.Logger) *PollCache {
	return &PollCache{
		client: client,
		logger: logger,
	}
}

func (pc *PollCache) CachePoll(ctx context.Context, pollID string, pollData interface{}, ttl time.Duration) error {
	key := fmt.Sprintf("poll:%s", pollID)

	jsonData, err := json.Marshal(pollData)
	if err != nil {
		pc.logger.Error("failed to marshal poll data",
			zap.String("poll_id", pollID),
			zap.Error(err),
		)
		return err
	}

	err = pc.client.Set(ctx, key, string(jsonData), ttl)
	if err != nil {
		pc.logger.Error("failed to cache poll",
			zap.String("poll_id", pollID),
			zap.Error(err),
		)
		return err
	}

	pc.logger.Debug("poll cached",
		zap.String("poll_id", pollID),
		zap.Duration("ttl", ttl),
	)
	return nil
}

func (pc *PollCache) GetCachedPoll(ctx context.Context, pollID string) (json.RawMessage, error) {
	key := fmt.Sprintf("poll:%s", pollID)

	data, err := pc.client.Get(ctx, key)
	if err != nil {
		pc.logger.Debug("poll not in cache",
			zap.String("poll_id", pollID),
		)
		return nil, err
	}

	return json.RawMessage(data), nil
}

func (pc *PollCache) InvalidatePoll(ctx context.Context, pollID string) error {
	key := fmt.Sprintf("poll:%s", pollID)
	err := pc.client.Delete(ctx, key)

	if err != nil {
		pc.logger.Error("failed to invalidate poll",
			zap.String("poll_id", pollID),
			zap.Error(err),
		)
		return err
	}

	pc.logger.Debug("poll cache invalidated", zap.String("poll_id", pollID))
	return nil
}

func (pc *PollCache) AddActivePoll(ctx context.Context, pollID string, expiresAt time.Time) error {
	key := "polls:active"
	score := float64(expiresAt.Unix())

	err := pc.client.GetClient().ZAdd(ctx, key, redis.Z{
		Score:  score,
		Member: pollID,
	}).Err()

	if err != nil {
		pc.logger.Error("failed to add active poll",
			zap.String("poll_id", pollID),
			zap.Error(err),
		)
		return err
	}

	return nil
}

func (pc *PollCache) RemoveActivePoll(ctx context.Context, pollID string) error {
	key := "polls:active"

	err := pc.client.GetClient().ZRem(ctx, key, pollID).Err()
	if err != nil {
		pc.logger.Error("failed to remove active poll",
			zap.String("poll_id", pollID),
			zap.Error(err),
		)
		return err
	}

	return nil
}
