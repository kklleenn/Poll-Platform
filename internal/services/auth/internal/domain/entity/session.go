package entity

import (
	"time"

	"github.com/google/uuid"
)

type Session struct {
	UserID       uuid.UUID
	RefreshToken string
	ExpiresAt    time.Time
	CreatedAt    time.Time
	IPAddress    string
	UserAgent    string
}

func NewSession(userID uuid.UUID, refreshToken string, ttl time.Duration, ip, userAgent string) *Session {
	now := time.Now()
	return &Session{
		UserID:       userID,
		RefreshToken: refreshToken,
		ExpiresAt:    now.Add(ttl),
		CreatedAt:    now,
		IPAddress:    ip,
		UserAgent:    userAgent,
	}
}

func (s *Session) IsExpired() bool {
	return time.Now().After(s.ExpiresAt)
}

func (s *Session) IsValid() bool {
	return !s.IsExpired()
}
