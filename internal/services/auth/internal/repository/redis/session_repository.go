package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/auth/internal/domain/entity"
	autherror "gitlab.crja72.ru/16-go/poll-platform/internal/services/auth/internal/domain/error"
)

type SessionRepository struct {
	client *redis.Client
}

func NewSessionRepository(client *redis.Client) *SessionRepository {
	return &SessionRepository{client: client}
}

func (r *SessionRepository) sessionKey(userID uuid.UUID, refreshToken string) string {
	return fmt.Sprintf("session:%s:%s", userID.String(), refreshToken)
}

func (r *SessionRepository) userSessionsKey(userID uuid.UUID) string {
	return fmt.Sprintf("user_sessions:%s", userID.String())
}

func (r *SessionRepository) Create(ctx context.Context, session *entity.Session) error {
	key := r.sessionKey(session.UserID, session.RefreshToken)
	ttl := time.Until(session.ExpiresAt)

	data, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("failed to marshal session: %w", err)
	}

	if err := r.client.Set(ctx, key, data, ttl).Err(); err != nil {
		return fmt.Errorf("failed to save session: %w", err)
	}

	userSessionsKey := r.userSessionsKey(session.UserID)
	if err := r.client.SAdd(ctx, userSessionsKey, session.RefreshToken).Err(); err != nil {
		return fmt.Errorf("failed to add session to user sessions set: %w", err)
	}

	if err := r.client.Expire(ctx, userSessionsKey, ttl).Err(); err != nil {
		// TODO: добавить logger
	}

	return nil
}

func (r *SessionRepository) Get(ctx context.Context, userID uuid.UUID, refreshToken string) (*entity.Session, error) {
	key := r.sessionKey(userID, refreshToken)

	data, err := r.client.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, autherror.ErrSessionNotFound
		}
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	var session entity.Session
	if err := json.Unmarshal([]byte(data), &session); err != nil {
		return nil, fmt.Errorf("failed to unmarshal session: %w", err)
	}

	return &session, nil
}

func (r *SessionRepository) Delete(ctx context.Context, userID uuid.UUID, refreshToken string) error {
	key := r.sessionKey(userID, refreshToken)

	result, err := r.client.Del(ctx, key).Result()
	if err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}

	if result == 0 {
		return autherror.ErrSessionNotFound
	}

	userSessionsKey := r.userSessionsKey(userID)
	if err := r.client.SRem(ctx, userSessionsKey, refreshToken).Err(); err != nil {
		// TODO: добавить logger
	}

	return nil
}

func (r *SessionRepository) DeleteAll(ctx context.Context, userID uuid.UUID) error {
	userSessionsKey := r.userSessionsKey(userID)

	refreshTokens, err := r.client.SMembers(ctx, userSessionsKey).Result()
	if err != nil {
		return fmt.Errorf("failed to get user sessions: %w", err)
	}

	if len(refreshTokens) == 0 {
		return nil
	}

	pipe := r.client.Pipeline()
	for _, refreshToken := range refreshTokens {
		key := r.sessionKey(userID, refreshToken)
		pipe.Del(ctx, key)
	}

	pipe.Del(ctx, userSessionsKey)

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("failed to delete all sessions: %w", err)
	}

	return nil
}
