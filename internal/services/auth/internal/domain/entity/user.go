package entity

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID
	Login        string
	PasswordHash string
	Name         string
	Role         string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	LastLoginAt  time.Time
}

func NewUser(login, passwordHash, name, role string) *User {
	now := time.Now()
	return &User{
		ID:           uuid.New(),
		Login:        login,
		PasswordHash: passwordHash,
		Name:         name,
		Role:         role,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

func (u *User) UpdateLastLogin() {
	now := time.Now()
	u.LastLoginAt = now
	u.UpdatedAt = now
}

// потом добавить (не)активных пользователей
func (u *User) IsActive() bool {
	return true
}
