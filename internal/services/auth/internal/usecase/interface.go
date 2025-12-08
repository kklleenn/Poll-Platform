package usecase

import (
	"context"

	"github.com/google/uuid"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/auth/internal/domain/entity"
)

type UserRepository interface {
	Create(ctx context.Context, user *entity.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	GetByLogin(ctx context.Context, login string) (*entity.User, error)
	Update(ctx context.Context, user *entity.User) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type SessionRepository interface {
	Create(ctx context.Context, session *entity.Session) error
	Get(ctx context.Context, userID uuid.UUID, refreshToken string) (*entity.Session, error)
	Delete(ctx context.Context, userID uuid.UUID, refreshToken string) error
	DeleteAll(ctx context.Context, userID uuid.UUID) error
}

type BlacklistRepository interface {
	Add(ctx context.Context, token string, ttl int64) error
	Exists(ctx context.Context, token string) (bool, error)
}
