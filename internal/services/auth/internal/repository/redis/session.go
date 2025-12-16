package redis

import (
	"context"
	"fmt"
	"time"

	redis_client "gitlab.crja72.ru/16-go/poll-platform/pkg/redis"
	"go.uber.org/zap"
)

type SessionStore struct {
	client *redis_client.Client
	logger *zap.Logger
}

func NewSessionStore(client *redis_client.Client, logger *zap.Logger) *SessionStore {
	return &SessionStore{
		client: client,
		logger: logger,
	}
}

func (ss *SessionStore) StoreRefreshToken(ctx context.Context, userID, tokenHash, token string, expiresAt time.Time) error {
	key := fmt.Sprintf("session:%s:%s", userID, tokenHash)
	ttl := time.Until(expiresAt)

	if ttl <= 0 {
		ttl = 30 * 24 * time.Hour
	}

	err := ss.client.Set(ctx, key, token, ttl)
	if err != nil {
		ss.logger.Error("failed to store refresh token",
			zap.String("user_id", userID),
			zap.Error(err),
		)
		return err
	}

	ss.logger.Debug("refresh token stored",
		zap.String("user_id", userID),
		zap.Duration("ttl", ttl),
	)
	return nil
}

func (ss *SessionStore) GetRefreshToken(ctx context.Context, userID, tokenHash string) (string, error) {
	key := fmt.Sprintf("session:%s:%s", userID, tokenHash)
	token, err := ss.client.Get(ctx, key)

	if err != nil {
		ss.logger.Debug("refresh token not found",
			zap.String("user_id", userID),
		)
		return "", err
	}

	return token, nil
}

func (ss *SessionStore) RevokeSession(ctx context.Context, userID, tokenHash string) error {
	key := fmt.Sprintf("session:%s:%s", userID, tokenHash)
	err := ss.client.Delete(ctx, key)

	if err != nil {
		ss.logger.Error("failed to revoke session",
			zap.String("user_id", userID),
			zap.Error(err),
		)
		return err
	}

	ss.logger.Info("session revoked", zap.String("user_id", userID))
	return nil
}

func (ss *SessionStore) AddToBlacklist(ctx context.Context, tokenHash string, expiry time.Duration) error {
	key := fmt.Sprintf("blacklist:%s", tokenHash)
	err := ss.client.Set(ctx, key, "blacklisted", expiry)

	if err != nil {
		ss.logger.Error("failed to blacklist token", zap.Error(err))
		return err
	}

	ss.logger.Debug("token blacklisted", zap.Duration("expiry", expiry))
	return nil
}

func (ss *SessionStore) IsBlacklisted(ctx context.Context, tokenHash string) (bool, error) {
	key := fmt.Sprintf("blacklist:%s", tokenHash)
	_, err := ss.client.Get(ctx, key)

	if err != nil {
		return false, nil
	}

	ss.logger.Debug("token is blacklisted")
	return true, nil
}
