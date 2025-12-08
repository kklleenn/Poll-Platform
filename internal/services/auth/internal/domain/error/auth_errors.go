package autherror

import "errors"

var (
	// аутентификация
	ErrInvalidCredentials = errors.New("invalid login or password")
	ErrUserNotFound       = errors.New("user not found")
	ErrUserAlreadyExists  = errors.New("user with this login already exists")
	ErrUserInactive       = errors.New("user is inactive")

	// токен
	ErrInvalidToken          = errors.New("invalid token")
	ErrExpiredToken          = errors.New("token expired")
	ErrTokenBlacklisted      = errors.New("token is blacklisted")
	ErrTokenGenerationFailed = errors.New("failed to generate token")

	// пароль
	ErrPasswordTooShort      = errors.New("password must be at least 8 characters")
	ErrPasswordTooLong       = errors.New("password must not exceed 72 characters")
	ErrPasswordTooWeak       = errors.New("password must contain uppercase, lowercase, number and special character")
	ErrPasswordHashingFailed = errors.New("failed to hash password")

	ErrInvalidEmail = errors.New("invalid email format")

	// сессия
	ErrSessionNotFound = errors.New("session not found")
	ErrSessionExpired  = errors.New("session expired")

	ErrEmptyLogin    = errors.New("login cannot be empty")
	ErrEmptyPassword = errors.New("password cannot be empty")
	ErrEmptyName     = errors.New("name cannot be empty")

	ErrInternal = errors.New("internal server error")
)
