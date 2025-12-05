package integration

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.crja72.ru/16-go/poll-platform/internal/proto/auth"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/auth/test/testdata"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestRegisterWithFixtures(t *testing.T) {
	cleanDatabase(t)

	ctx := context.Background()

	for i, user := range testdata.ValidUsers {
		t.Run(user.Login, func(t *testing.T) {
			req := &auth.RegisterRequest{
				Login:    user.Login,
				Password: user.Password,
				Name:     user.Name,
			}

			resp, err := authClient.Register(ctx, req)
			require.NoError(t, err, "user %d should register successfully", i)
			require.NotNil(t, resp)
			assert.NotEmpty(t, resp.Access)
			assert.NotEmpty(t, resp.Refresh)
		})
	}
}

func TestInvalidPasswordsWithFixtures(t *testing.T) {
	cleanDatabase(t)

	ctx := context.Background()

	for i := 0; i < len(testdata.InvalidPasswords); i++ {
		password, description := testdata.GetInvalidPassword(i)

		t.Run(description, func(t *testing.T) {
			req := &auth.RegisterRequest{
				Login:    "testuser@example.com",
				Password: password,
				Name:     "Test User",
			}

			resp, err := authClient.Register(ctx, req)
			require.Error(t, err, "password '%s' should fail", description)
			require.Nil(t, resp)

			st, ok := status.FromError(err)
			require.True(t, ok)
			assert.Equal(t, codes.InvalidArgument, st.Code())
		})
	}
}

func TestMultipleUsersLoginFlow(t *testing.T) {
	cleanDatabase(t)

	ctx := context.Background()

	tokens := make(map[string]string)

	for _, user := range testdata.ValidUsers {
		registerReq := &auth.RegisterRequest{
			Login:    user.Login,
			Password: user.Password,
			Name:     user.Name,
		}

		registerResp, err := authClient.Register(ctx, registerReq)
		require.NoError(t, err)

		tokens[user.Login] = registerResp.Access
	}

	for login, token := range tokens {
		t.Run("validate_"+login, func(t *testing.T) {
			validateResp, err := authClient.Validate(ctx, &auth.ValidateRequest{
				Access: token,
			})
			require.NoError(t, err)
			assert.True(t, validateResp.Valid)
		})
	}

	for _, user := range testdata.ValidUsers {
		t.Run("login_"+user.Login, func(t *testing.T) {
			loginResp, err := authClient.Login(ctx, &auth.LoginRequest{
				Login:    user.Login,
				Password: user.Password,
			})
			require.NoError(t, err)
			assert.NotEmpty(t, loginResp.Access)
			assert.NotEmpty(t, loginResp.Refresh)

			assert.NotEqual(t, tokens[user.Login], loginResp.Access)
		})
	}
}
