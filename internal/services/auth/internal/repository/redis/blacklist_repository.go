package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type BlacklistRepository struct {
	client *redis.Client
}

func NewBlacklistRepository(client *redis.Client) *BlacklistRepository {
	return &BlacklistRepository{client: client}
}

func (r *BlacklistRepository) blacklistKey(token string) string {
	return fmt.Sprintf("blacklist:%s", token)
}

func (r *BlacklistRepository) Add(ctx context.Context, token string, ttl int64) error {
	key := r.blacklistKey(token)
	duration := time.Duration(ttl) * time.Second

	if err := r.client.Set(ctx, key, "1", duration).Err(); err != nil {
		return fmt.Errorf("failed to add token to blacklist: %w", err)
	}

	return nil
}

func (r *BlacklistRepository) Exists(ctx context.Context, token string) (bool, error) {
	key := r.blacklistKey(token)

	result, err := r.client.Exists(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check token in blacklist: %w", err)
	}

	return result > 0, nil
}
