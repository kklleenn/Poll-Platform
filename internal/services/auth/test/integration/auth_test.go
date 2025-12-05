package integration

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.crja72.ru/16-go/poll-platform/internal/proto/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestRegister(t *testing.T) {
	cleanDatabase(t)

	tests := []struct {
		name    string
		request *auth.RegisterRequest
		wantErr bool
		errCode codes.Code
		errMsg  string
	}{
		{
			name: "successful registration",
			request: &auth.RegisterRequest{
				Login:    "success@example.com",
				Password: "StrongPass123!",
				Name:     "Test User",
			},
			wantErr: false,
		},
		{
			name: "empty login",
			request: &auth.RegisterRequest{
				Login:    "",
				Password: "StrongPass123!",
				Name:     "Test User",
			},
			wantErr: true,
			errCode: codes.InvalidArgument,
			errMsg:  "login is required",
		},
		{
			name: "empty password",
			request: &auth.RegisterRequest{
				Login:    "emptypass@example.com",
				Password: "",
				Name:     "Test User",
			},
			wantErr: true,
			errCode: codes.InvalidArgument,
			errMsg:  "password is required",
		},
		{
			name: "empty name",
			request: &auth.RegisterRequest{
				Login:    "emptyname@example.com",
				Password: "StrongPass123!",
				Name:     "",
			},
			wantErr: true,
			errCode: codes.InvalidArgument,
			errMsg:  "name is required",
		},
		{
			name: "weak password - too short",
			request: &auth.RegisterRequest{
				Login:    "tooshort@example.com",
				Password: "Short1!",
				Name:     "Test User",
			},
			wantErr: true,
			errCode: codes.InvalidArgument,
			errMsg:  "password must be at least 8 characters",
		},
		{
			name: "weak password - no special char",
			request: &auth.RegisterRequest{
				Login:    "nospecial@example.com",
				Password: "Password123",
				Name:     "Test User",
			},
			wantErr: true,
			errCode: codes.InvalidArgument,
			errMsg:  "password must contain uppercase, lowercase, number and special character",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			resp, err := authClient.Register(ctx, tt.request)

			if tt.wantErr {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok, "error should be gRPC status")
				assert.Equal(t, tt.errCode, st.Code())
				assert.Contains(t, st.Message(), tt.errMsg)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, resp)
			assert.NotEmpty(t, resp.Access)
			assert.NotEmpty(t, resp.Refresh)
		})
	}
}

func TestRegisterDuplicate(t *testing.T) {
	cleanDatabase(t)

	ctx := context.Background()

	req := &auth.RegisterRequest{
		Login:    "duplicate@example.com",
		Password: "StrongPass123!",
		Name:     "Duplicate User",
	}

	resp1, err := authClient.Register(ctx, req)
	require.NoError(t, err)
	require.NotNil(t, resp1)

	resp2, err := authClient.Register(ctx, req)
	require.Error(t, err)
	require.Nil(t, resp2)

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.AlreadyExists, st.Code())
	assert.Contains(t, st.Message(), "user with this login already exists")
}

func TestLogin(t *testing.T) {
	cleanDatabase(t)

	ctx := context.Background()

	registerReq := &auth.RegisterRequest{
		Login:    "loginuser@example.com",
		Password: "StrongPass123!",
		Name:     "Login User",
	}

	_, err := authClient.Register(ctx, registerReq)
	require.NoError(t, err)

	tests := []struct {
		name    string
		request *auth.LoginRequest
		wantErr bool
		errCode codes.Code
		errMsg  string
	}{
		{
			name: "successful login",
			request: &auth.LoginRequest{
				Login:    "loginuser@example.com",
				Password: "StrongPass123!",
			},
			wantErr: false,
		},
		{
			name: "wrong password",
			request: &auth.LoginRequest{
				Login:    "loginuser@example.com",
				Password: "WrongPassword123!",
			},
			wantErr: true,
			errCode: codes.Unauthenticated,
			errMsg:  "invalid login or password",
		},
		{
			name: "non-existent user",
			request: &auth.LoginRequest{
				Login:    "nonexistent@example.com",
				Password: "StrongPass123!",
			},
			wantErr: true,
			errCode: codes.Unauthenticated,
			errMsg:  "invalid login or password",
		},
		{
			name: "empty login",
			request: &auth.LoginRequest{
				Login:    "",
				Password: "StrongPass123!",
			},
			wantErr: true,
			errCode: codes.InvalidArgument,
			errMsg:  "login is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			resp, err := authClient.Login(ctx, tt.request)

			if tt.wantErr {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				assert.Equal(t, tt.errCode, st.Code())
				assert.Contains(t, st.Message(), tt.errMsg)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, resp)
			assert.NotEmpty(t, resp.Access)
			assert.NotEmpty(t, resp.Refresh)
		})
	}
}

func TestValidate(t *testing.T) {
	cleanDatabase(t)

	ctx := context.Background()

	registerReq := &auth.RegisterRequest{
		Login:    "validateuser@example.com",
		Password: "StrongPass123!",
		Name:     "Validate User",
	}

	registerResp, err := authClient.Register(ctx, registerReq)
	require.NoError(t, err)

	tests := []struct {
		name        string
		accessToken string
		wantValid   bool
	}{
		{
			name:        "valid token",
			accessToken: registerResp.Access,
			wantValid:   true,
		},
		{
			name:        "invalid token",
			accessToken: "invalid-token-123",
			wantValid:   false,
		},
		{
			name:        "empty token",
			accessToken: "",
			wantValid:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			req := &auth.ValidateRequest{
				Access: tt.accessToken,
			}

			resp, err := authClient.Validate(ctx, req)
			require.NoError(t, err)
			require.NotNil(t, resp)

			assert.Equal(t, tt.wantValid, resp.Valid)
		})
	}
}

func TestRefresh(t *testing.T) {
	cleanDatabase(t)

	ctx := context.Background()

	registerReq := &auth.RegisterRequest{
		Login:    "refreshuser@example.com",
		Password: "StrongPass123!",
		Name:     "Refresh User",
	}

	registerResp, err := authClient.Register(ctx, registerReq)
	require.NoError(t, err)

	tests := []struct {
		name         string
		refreshToken string
		wantErr      bool
		errCode      codes.Code
	}{
		{
			name:         "valid refresh token",
			refreshToken: registerResp.Refresh,
			wantErr:      false,
		},
		{
			name:         "invalid refresh token",
			refreshToken: "invalid-refresh-token",
			wantErr:      true,
			errCode:      codes.Unauthenticated,
		},
		{
			name:         "empty refresh token",
			refreshToken: "",
			wantErr:      true,
			errCode:      codes.InvalidArgument,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			req := &auth.RefreshRequest{
				Refresh: tt.refreshToken,
			}

			resp, err := authClient.Refresh(ctx, req)

			if tt.wantErr {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				assert.Equal(t, tt.errCode, st.Code())
				return
			}

			require.NoError(t, err)
			require.NotNil(t, resp)
			assert.NotEmpty(t, resp.Access)
		})
	}
}

func TestFullAuthFlow(t *testing.T) {
	cleanDatabase(t)

	ctx := context.Background()

	t.Log("Step 1: Register user")
	registerReq := &auth.RegisterRequest{
		Login:    "flowuser@example.com",
		Password: "StrongPass123!",
		Name:     "Flow User",
	}

	registerResp, err := authClient.Register(ctx, registerReq)
	require.NoError(t, err)
	require.NotNil(t, registerResp)

	accessToken1 := registerResp.Access
	refreshToken := registerResp.Refresh

	t.Log("Step 2: Validate access token")
	validateResp, err := authClient.Validate(ctx, &auth.ValidateRequest{
		Access: accessToken1,
	})
	require.NoError(t, err)
	assert.True(t, validateResp.Valid)

	t.Log("Step 3: Login")
	loginResp, err := authClient.Login(ctx, &auth.LoginRequest{
		Login:    registerReq.Login,
		Password: registerReq.Password,
	})
	require.NoError(t, err)
	require.NotNil(t, loginResp)

	accessToken2 := loginResp.Access
	assert.NotEqual(t, accessToken1, accessToken2, "новые токены должны отличаться")

	t.Log("Step 4: Validate new access token")
	validateResp2, err := authClient.Validate(ctx, &auth.ValidateRequest{
		Access: accessToken2,
	})
	require.NoError(t, err)
	assert.True(t, validateResp2.Valid)

	t.Log("Step 5: Refresh token")
	refreshResp, err := authClient.Refresh(ctx, &auth.RefreshRequest{
		Refresh: refreshToken,
	})
	require.NoError(t, err)
	require.NotNil(t, refreshResp)

	accessToken3 := refreshResp.Access
	assert.NotEmpty(t, accessToken3)

	t.Log("Step 6: Validate refreshed token")
	validateResp3, err := authClient.Validate(ctx, &auth.ValidateRequest{
		Access: accessToken3,
	})
	require.NoError(t, err)
	assert.True(t, validateResp3.Valid)
}

func TestConcurrentRegistrations(t *testing.T) {
	cleanDatabase(t)

	const numUsers = 10

	errChan := make(chan error, numUsers)

	for i := 0; i < numUsers; i++ {
		go func(index int) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()

			req := &auth.RegisterRequest{
				Login:    fmt.Sprintf("concurrent%d@example.com", index),
				Password: "StrongPass123!",
				Name:     fmt.Sprintf("Concurrent User %d", index),
			}

			_, err := authClient.Register(ctx, req)
			errChan <- err
		}(i)
	}

	for i := 0; i < numUsers; i++ {
		err := <-errChan
		assert.NoError(t, err, "concurrent registration %d should succeed", i)
	}
}

func TestPasswordLength(t *testing.T) {
	cleanDatabase(t)

	ctx := context.Background()

	longPassword := strings.Repeat("A", 60) + "bcrypt1!"
	longPassword = longPassword + "12345"

	t.Logf("Password length: %d", len(longPassword))
	require.Equal(t, 73, len(longPassword), "password should be exactly 73 characters")

	req := &auth.RegisterRequest{
		Login:    "longpass@example.com",
		Password: longPassword,
		Name:     "Long Password User",
	}

	resp, err := authClient.Register(ctx, req)
	require.Error(t, err, "password with 73 characters should fail")
	require.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.InvalidArgument, st.Code())
	assert.Contains(t, st.Message(), "password must not exceed 72 characters")
}
