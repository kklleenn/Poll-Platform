package usecase

import (
	"context"

	"github.com/google/uuid"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/auth/internal/domain/entity"
	autherror "gitlab.crja72.ru/16-go/poll-platform/internal/services/auth/internal/domain/error"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/auth/internal/domain/valueobject"
)

type AuthUseCase struct {
	userRepo    UserRepository
	sessionRepo SessionRepository
	tokenUC     *TokenUseCase
}

func NewAuthUseCase(
	userRepo UserRepository,
	sessionRepo SessionRepository,
	tokenUC *TokenUseCase,
) *AuthUseCase {
	return &AuthUseCase{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		tokenUC:     tokenUC,
	}
}

type RegisterInput struct {
	Login    string
	Password string
	Name     string
}

type RegisterOutput struct {
	AccessToken  string
	RefreshToken string
	UserID       uuid.UUID
}

func (uc *AuthUseCase) Register(ctx context.Context, input RegisterInput) (*RegisterOutput, error) {
	if input.Login == "" {
		return nil, autherror.ErrEmptyLogin
	}
	if input.Password == "" {
		return nil, autherror.ErrEmptyPassword
	}
	if input.Name == "" {
		return nil, autherror.ErrEmptyName
	}

	existingUser, err := uc.userRepo.GetByLogin(ctx, input.Login)
	if err == nil && existingUser != nil {
		return nil, autherror.ErrUserAlreadyExists
	}

	password, err := valueobject.NewPasswordFromPlain(input.Password)
	if err != nil {
		return nil, err
	}

	user := entity.NewUser(
		input.Login,
		password.Hash(),
		input.Name,
		string(valueobject.RoleUser),
	)

	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	accessToken, err := uc.tokenUC.GenerateAccessToken(user.ID, user.Login, user.Role)
	if err != nil {
		return nil, err
	}

	refreshToken, err := uc.tokenUC.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, err
	}

	session := entity.NewSession(
		user.ID,
		refreshToken,
		uc.tokenUC.refreshTTL,
		"",
		"",
	)

	if err := uc.sessionRepo.Create(ctx, session); err != nil {
		return nil, err
	}

	return &RegisterOutput{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		UserID:       user.ID,
	}, nil
}

type LoginInput struct {
	Login    string
	Password string
}

type LoginOutput struct {
	AccessToken  string
	RefreshToken string
	UserID       uuid.UUID
}

func (uc *AuthUseCase) Login(ctx context.Context, input LoginInput) (*LoginOutput, error) {
	if input.Login == "" {
		return nil, autherror.ErrEmptyLogin
	}
	if input.Password == "" {
		return nil, autherror.ErrEmptyPassword
	}

	user, err := uc.userRepo.GetByLogin(ctx, input.Login)
	if err != nil {
		return nil, autherror.ErrInvalidCredentials
	}

	if !user.IsActive() {
		return nil, autherror.ErrUserInactive
	}

	password := valueobject.NewPasswordFromHash(user.PasswordHash)
	if !password.Compare(input.Password) {
		return nil, autherror.ErrInvalidCredentials
	}

	user.UpdateLastLogin()
	if err := uc.userRepo.Update(ctx, user); err != nil {
	}

	accessToken, err := uc.tokenUC.GenerateAccessToken(user.ID, user.Login, user.Role)
	if err != nil {
		return nil, err
	}

	refreshToken, err := uc.tokenUC.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, err
	}

	session := entity.NewSession(
		user.ID,
		refreshToken,
		uc.tokenUC.refreshTTL,
		"",
		"",
	)

	if err := uc.sessionRepo.Create(ctx, session); err != nil {
		return nil, err
	}

	return &LoginOutput{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		UserID:       user.ID,
	}, nil
}

type RefreshInput struct {
	RefreshToken string
}

type RefreshOutput struct {
	AccessToken string
}

func (uc *AuthUseCase) Refresh(ctx context.Context, input RefreshInput) (*RefreshOutput, error) {
	userID, err := uc.tokenUC.ValidateRefreshToken(input.RefreshToken)
	if err != nil {
		return nil, err
	}

	session, err := uc.sessionRepo.Get(ctx, userID, input.RefreshToken)
	if err != nil {
		return nil, autherror.ErrSessionNotFound
	}

	if session.IsExpired() {
		_ = uc.sessionRepo.Delete(ctx, userID, input.RefreshToken)
		return nil, autherror.ErrSessionExpired
	}

	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, autherror.ErrUserNotFound
	}

	if !user.IsActive() {
		return nil, autherror.ErrUserInactive
	}

	accessToken, err := uc.tokenUC.GenerateAccessToken(user.ID, user.Login, user.Role)
	if err != nil {
		return nil, err
	}

	return &RefreshOutput{
		AccessToken: accessToken,
	}, nil
}

type ValidateInput struct {
	AccessToken string
}

type ValidateOutput struct {
	Valid  bool
	UserID uuid.UUID
	Login  string
	Role   string
}

func (uc *AuthUseCase) Validate(ctx context.Context, input ValidateInput) (*ValidateOutput, error) {
	claims, err := uc.tokenUC.ValidateAccessToken(ctx, input.AccessToken)
	if err != nil {
		return &ValidateOutput{Valid: false}, nil
	}

	return &ValidateOutput{
		Valid:  true,
		UserID: claims.UserID,
		Login:  claims.Login,
		Role:   claims.Role,
	}, nil
}

func (uc *AuthUseCase) Logout(ctx context.Context, accessToken, refreshToken string) error {
	claims, err := uc.tokenUC.ValidateAccessToken(ctx, accessToken)
	if err != nil {
		return err
	}

	if err := uc.tokenUC.InvalidateToken(ctx, accessToken); err != nil {
		return err
	}

	if err := uc.sessionRepo.Delete(ctx, claims.UserID, refreshToken); err != nil {
		return err
	}

	return nil
}
