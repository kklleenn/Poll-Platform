package testdata

import (
	"time"

	"github.com/google/uuid"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/auth/internal/domain/entity"
)

type TestUser struct {
	Login    string
	Password string
	Name     string
	Role     string
}

var ValidUsers = []TestUser{
	{
		Login:    "john.doe@example.com",
		Password: "SecurePass123!",
		Name:     "John Doe",
		Role:     "user",
	},
	{
		Login:    "jane.smith@example.com",
		Password: "AnotherPass456!",
		Name:     "Jane Smith",
		Role:     "user",
	},
	{
		Login:    "admin@example.com",
		Password: "AdminPass789!",
		Name:     "Admin User",
		Role:     "admin",
	},
}

var InvalidPasswords = []struct {
	Password    string
	Description string
}{
	{
		Password:    "short",
		Description: "too short",
	},
	{
		Password:    "nouppercase123!",
		Description: "no uppercase letter",
	},
	{
		Password:    "NOLOWERCASE123!",
		Description: "no lowercase letter",
	},
	{
		Password:    "NoNumbers!",
		Description: "no numbers",
	},
	{
		Password:    "NoSpecialChar123",
		Description: "no special character",
	},
	{
		Password:    "Pass123!Pass123!Pass123!Pass123!Pass123!Pass123!Pass123!Pass123!Pass123!Pass123!",
		Description: "exceeds 72 characters",
	},
}

func CreateTestUser(login, passwordHash, name, role string) *entity.User {
	now := time.Now()
	return &entity.User{
		ID:           uuid.New(),
		Login:        login,
		PasswordHash: passwordHash,
		Name:         name,
		Role:         role,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

func CreateTestSession(userID uuid.UUID, refreshToken string, ttl time.Duration) *entity.Session {
	now := time.Now()
	return &entity.Session{
		UserID:       userID,
		RefreshToken: refreshToken,
		ExpiresAt:    now.Add(ttl),
		CreatedAt:    now,
		IPAddress:    "127.0.0.1",
		UserAgent:    "Mozilla/5.0 (Test Agent)",
	}
}

func GetValidTestUser(index int) TestUser {
	if index < 0 || index >= len(ValidUsers) {
		return ValidUsers[0]
	}
	return ValidUsers[index]
}

func GetInvalidPassword(index int) (string, string) {
	if index < 0 || index >= len(InvalidPasswords) {
		return InvalidPasswords[0].Password, InvalidPasswords[0].Description
	}
	return InvalidPasswords[index].Password, InvalidPasswords[index].Description
}
