package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	autherror "gitlab.crja72.ru/16-go/poll-platform/internal/services/auth/internal/domain/error"
)

type TokenUseCase struct {
	accessSecret  string
	refreshSecret string
	accessTTL     time.Duration
	refreshTTL    time.Duration
	blacklist     BlacklistRepository
}

type Claims struct {
	UserID uuid.UUID `json:"user_id"`
	Login  string    `json:"login"`
	Role   string    `json:"role"`
	jwt.RegisteredClaims
}

func NewTokenUseCase(
	accessSecret, refreshSecret string,
	accessTTL, refreshTTL time.Duration,
	blacklist BlacklistRepository,
) *TokenUseCase {
	return &TokenUseCase{
		accessSecret:  accessSecret,
		refreshSecret: refreshSecret,
		accessTTL:     accessTTL,
		refreshTTL:    refreshTTL,
		blacklist:     blacklist,
	}
}

func (uc *TokenUseCase) GenerateAccessToken(userID uuid.UUID, login, role string) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID: userID,
		Login:  login,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(uc.accessTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ID:        uuid.New().String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(uc.accessSecret))
	if err != nil {
		return "", autherror.ErrTokenGenerationFailed
	}

	return signedToken, nil
}

func (uc *TokenUseCase) GenerateRefreshToken(userID uuid.UUID) (string, error) {
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   userID.String(),
		ExpiresAt: jwt.NewNumericDate(now.Add(uc.refreshTTL)),
		IssuedAt:  jwt.NewNumericDate(now),
		NotBefore: jwt.NewNumericDate(now),
		ID:        uuid.New().String(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(uc.refreshSecret))
	if err != nil {
		return "", autherror.ErrTokenGenerationFailed
	}

	return signedToken, nil
}

func (uc *TokenUseCase) ValidateAccessToken(ctx context.Context, tokenString string) (*Claims, error) {
	exists, err := uc.blacklist.Exists(ctx, tokenString)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, autherror.ErrTokenBlacklisted
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(uc.accessSecret), nil
	})

	if err != nil {
		return nil, autherror.ErrInvalidToken
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, autherror.ErrInvalidToken
}

func (uc *TokenUseCase) ValidateRefreshToken(tokenString string) (uuid.UUID, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(uc.refreshSecret), nil
	})

	if err != nil {
		return uuid.Nil, autherror.ErrInvalidToken
	}

	if claims, ok := token.Claims.(*jwt.RegisteredClaims); ok && token.Valid {
		userID, err := uuid.Parse(claims.Subject)
		if err != nil {
			return uuid.Nil, autherror.ErrInvalidToken
		}
		return userID, nil
	}

	return uuid.Nil, autherror.ErrInvalidToken
}

func (uc *TokenUseCase) InvalidateToken(ctx context.Context, tokenString string) error {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(uc.accessSecret), nil
	})

	if err != nil {
		return autherror.ErrInvalidToken
	}

	if claims, ok := token.Claims.(*Claims); ok {
		ttl := time.Until(claims.ExpiresAt.Time).Seconds()
		if ttl > 0 {
			return uc.blacklist.Add(ctx, tokenString, int64(ttl))
		}
	}

	return nil
}
