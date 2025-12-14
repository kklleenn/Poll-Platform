package grpc

import (
	"context"
	"errors"

	"gitlab.crja72.ru/16-go/poll-platform/internal/proto/auth"
	autherror "gitlab.crja72.ru/16-go/poll-platform/internal/services/auth/internal/domain/error"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/auth/internal/usecase"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	logger_key = "auth_logger"
)

type AuthHandler struct {
	auth.UnimplementedAuthServiceServer
	authUC *usecase.AuthUseCase
}

func NewAuthHandler(authUC *usecase.AuthUseCase) *AuthHandler {
	return &AuthHandler{
		authUC: authUC,
	}
}

func (h *AuthHandler) Register(ctx context.Context, req *auth.RegisterRequest) (*auth.RegisterResponse, error) {
	if req.Login == "" {
		return nil, status.Error(codes.InvalidArgument, "login is required")
	}
	if req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "password is required")
	}
	if req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}

	output, err := h.authUC.Register(ctx, usecase.RegisterInput{
		Login:    req.Login,
		Password: req.Password,
		Name:     req.Name,
	})

	if err != nil {
		return nil, h.mapError(err)
	}

	return &auth.RegisterResponse{
		Access:  output.AccessToken,
		Refresh: output.RefreshToken,
	}, nil
}

func (h *AuthHandler) Login(ctx context.Context, req *auth.LoginRequest) (*auth.LoginResponse, error) {
	if req.Login == "" {
		return nil, status.Error(codes.InvalidArgument, "login is required")
	}
	if req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "password is required")
	}

	output, err := h.authUC.Login(ctx, usecase.LoginInput{
		Login:    req.Login,
		Password: req.Password,
	})

	if err != nil {
		return nil, h.mapError(err)
	}

	return &auth.LoginResponse{
		Access:  output.AccessToken,
		Refresh: output.RefreshToken,
	}, nil
}

func (h *AuthHandler) Refresh(ctx context.Context, req *auth.RefreshRequest) (*auth.RefreshResponse, error) {
	if req.Refresh == "" {
		return nil, status.Error(codes.InvalidArgument, "refresh token is required")
	}

	output, err := h.authUC.Refresh(ctx, usecase.RefreshInput{
		RefreshToken: req.Refresh,
	})

	if err != nil {
		return nil, h.mapError(err)
	}

	return &auth.RefreshResponse{
		Access: output.AccessToken,
	}, nil
}

func (h *AuthHandler) Validate(ctx context.Context, req *auth.ValidateRequest) (*auth.ValidateResponse, error) {
	if req.Access == "" {
		return &auth.ValidateResponse{
			Valid: false,
		}, nil
	}

	output, err := h.authUC.Validate(ctx, usecase.ValidateInput{
		AccessToken: req.Access,
	})

	if err != nil {
		return &auth.ValidateResponse{
			Valid: false,
		}, nil
	}

	return &auth.ValidateResponse{
		Valid:  output.Valid,
		UserId: output.UserID.String(),
		Login:  output.Login,
		Role:   output.Role,
	}, nil
}

func (h *AuthHandler) Logout(ctx context.Context, req *auth.LogoutRequest) (*auth.LogoutResponse, error) {
	if req.Refresh == "" {
		return nil, status.Error(codes.InvalidArgument, "refresh token is required")
	}

	if req.Access == "" {
		return nil, status.Error(codes.InvalidArgument, "access token is required")
	}

	err := h.authUC.Logout(ctx, req.Access, req.Refresh)
	if err != nil {
		return nil, err
	}
	return &auth.LogoutResponse{}, nil
}

func (h *AuthHandler) mapError(err error) error {
	switch {
	case errors.Is(err, autherror.ErrInvalidCredentials):
		return status.Error(codes.Unauthenticated, "invalid login or password")

	case errors.Is(err, autherror.ErrUserNotFound):
		return status.Error(codes.NotFound, "user not found")

	case errors.Is(err, autherror.ErrUserAlreadyExists):
		return status.Error(codes.AlreadyExists, "user with this login already exists")

	case errors.Is(err, autherror.ErrUserInactive):
		return status.Error(codes.PermissionDenied, "user is inactive")

	case errors.Is(err, autherror.ErrInvalidToken):
		return status.Error(codes.Unauthenticated, "invalid token")

	case errors.Is(err, autherror.ErrExpiredToken):
		return status.Error(codes.Unauthenticated, "token expired")

	case errors.Is(err, autherror.ErrTokenBlacklisted):
		return status.Error(codes.Unauthenticated, "token is blacklisted")

	case errors.Is(err, autherror.ErrSessionNotFound):
		return status.Error(codes.NotFound, "session not found")

	case errors.Is(err, autherror.ErrSessionExpired):
		return status.Error(codes.Unauthenticated, "session expired")

	case errors.Is(err, autherror.ErrPasswordTooShort):
		return status.Error(codes.InvalidArgument, "password must be at least 8 characters")

	case errors.Is(err, autherror.ErrPasswordTooLong):
		return status.Error(codes.InvalidArgument, "password must not exceed 72 characters")

	case errors.Is(err, autherror.ErrPasswordTooWeak):
		return status.Error(codes.InvalidArgument, "password must contain uppercase, lowercase, number and special character")

	case errors.Is(err, autherror.ErrInvalidEmail):
		return status.Error(codes.InvalidArgument, "invalid email format")

	case errors.Is(err, autherror.ErrEmptyLogin):
		return status.Error(codes.InvalidArgument, "login cannot be empty")

	case errors.Is(err, autherror.ErrEmptyPassword):
		return status.Error(codes.InvalidArgument, "password cannot be empty")

	case errors.Is(err, autherror.ErrEmptyName):
		return status.Error(codes.InvalidArgument, "name cannot be empty")

	default:
		return status.Error(codes.Internal, err.Error())
	}
}

func (h *AuthHandler) RegistLoggerInterceptor(logger *zap.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		ctx = WithLogger(ctx, logger)
		return handler(ctx, req)
	}
}

func (h *AuthHandler) LoggingInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		resp, err = handler(ctx, req)
		logger := ctx.Value(logger_key).(*zap.Logger)
		if err != nil {
			logger.Error(h.mapError(err).Error())
		} else {
			logger.Info("successful completion")
		}

		return resp, err
	}
}

func WithLogger(ctx context.Context, logger *zap.Logger) context.Context {
	return context.WithValue(ctx, logger_key, logger)
}
