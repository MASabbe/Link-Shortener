package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"link-shortener/internal/config"
	authDomain "link-shortener/internal/features/auth/domain"
	"link-shortener/internal/features/auth/dto"
	userDomain "link-shortener/internal/features/users/domain"
	"link-shortener/internal/shared/auth"
	sharedDomain "link-shortener/internal/shared/domain"
)

type mockUserRepo struct {
	users map[uuid.UUID]*userDomain.User
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{users: make(map[uuid.UUID]*userDomain.User)}
}

func (m *mockUserRepo) Create(ctx context.Context, user *userDomain.User) error {
	m.users[user.ID] = user
	return nil
}

func (m *mockUserRepo) GetByID(ctx context.Context, id uuid.UUID) (*userDomain.User, error) {
	u, exists := m.users[id]
	if !exists {
		return nil, sharedDomain.NewNotFoundError("User not found")
	}
	return u, nil
}

func (m *mockUserRepo) GetByEmail(ctx context.Context, email string) (*userDomain.User, error) {
	for _, u := range m.users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, sharedDomain.NewNotFoundError("User not found")
}

func (m *mockUserRepo) Update(ctx context.Context, user *userDomain.User) error {
	m.users[user.ID] = user
	return nil
}

func (m *mockUserRepo) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	for _, u := range m.users {
		if u.Email == email {
			return true, nil
		}
	}
	return false, nil
}

type mockAuthRepo struct {
	tokens map[string]*authDomain.RefreshToken
}

func newMockAuthRepo() *mockAuthRepo {
	return &mockAuthRepo{tokens: make(map[string]*authDomain.RefreshToken)}
}

func (m *mockAuthRepo) SaveRefreshToken(ctx context.Context, token *authDomain.RefreshToken) error {
	m.tokens[token.TokenHash] = token
	return nil
}

func (m *mockAuthRepo) GetRefreshTokenByHash(ctx context.Context, tokenHash string) (*authDomain.RefreshToken, error) {
	t, exists := m.tokens[tokenHash]
	if !exists {
		return nil, sharedDomain.NewUnauthorizedError("Token not found")
	}
	return t, nil
}

func (m *mockAuthRepo) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	t, exists := m.tokens[tokenHash]
	if exists {
		now := time.Now().UTC()
		t.RevokedAt = &now
	}
	return nil
}

func (m *mockAuthRepo) RevokeAllUserRefreshTokens(ctx context.Context, userID uuid.UUID) error {
	now := time.Now().UTC()
	for _, t := range m.tokens {
		if t.UserID == userID {
			t.RevokedAt = &now
		}
	}
	return nil
}

func TestAuthUseCase(t *testing.T) {
	userRepo := newMockUserRepo()
	authRepo := newMockAuthRepo()
	jwtCfg := config.JWTConfig{
		Secret:            "test-secret-key-32-chars-long-123456789",
		AccessExpiration:  15 * time.Minute,
		RefreshExpiration: 7 * 24 * time.Hour,
		Issuer:            "link-shortener",
	}
	jwtService := auth.NewJWTService(jwtCfg)
	uc := NewAuthUseCase(userRepo, authRepo, jwtService, jwtCfg)
	ctx := context.Background()

	t.Run("Register New User Successfully", func(t *testing.T) {
		req := dto.RegisterRequest{
			Email:       "bob@example.com",
			Password:    "SecurePass123!",
			DisplayName: "Bob Builder",
		}
		resp, err := uc.Register(ctx, req, "127.0.0.1", "TestAgent")
		require.NoError(t, err)
		assert.Equal(t, "bob@example.com", resp.User.Email)
		assert.Equal(t, "Bob Builder", resp.User.DisplayName)
		assert.NotEmpty(t, resp.AccessToken)
		assert.NotEmpty(t, resp.RefreshToken)
		assert.Equal(t, "Bearer", resp.TokenType)

		// Verify claims of access token
		claims, err := jwtService.ValidateAccessToken(resp.AccessToken)
		require.NoError(t, err)
		assert.Equal(t, resp.User.ID, claims.UserID)
		assert.Equal(t, "bob@example.com", claims.Email)
	})

	t.Run("Register Duplicate Email Fails", func(t *testing.T) {
		req := dto.RegisterRequest{
			Email:    "bob@example.com",
			Password: "AnotherPassword123!",
		}
		_, err := uc.Register(ctx, req, "127.0.0.1", "TestAgent")
		require.Error(t, err)
		var appErr *sharedDomain.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, sharedDomain.CodeConflict, appErr.Code())
	})

	t.Run("Login Successfully", func(t *testing.T) {
		loginReq := dto.LoginRequest{
			Email:    "bob@example.com",
			Password: "SecurePass123!",
		}
		resp, err := uc.Login(ctx, loginReq, "127.0.0.1", "TestAgent")
		require.NoError(t, err)
		assert.Equal(t, "bob@example.com", resp.User.Email)
		assert.NotEmpty(t, resp.AccessToken)
		assert.NotEmpty(t, resp.RefreshToken)
	})

	t.Run("Login Invalid Password Fails with Generic Error", func(t *testing.T) {
		loginReq := dto.LoginRequest{
			Email:    "bob@example.com",
			Password: "WrongPassword!",
		}
		_, err := uc.Login(ctx, loginReq, "127.0.0.1", "TestAgent")
		require.Error(t, err)
		var appErr *sharedDomain.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, sharedDomain.CodeUnauthorized, appErr.Code())
		assert.Equal(t, "Invalid email or password", appErr.Message())
	})

	t.Run("Login Non-existent User Fails with Generic Error", func(t *testing.T) {
		loginReq := dto.LoginRequest{
			Email:    "nonexistent@example.com",
			Password: "Password123!",
		}
		_, err := uc.Login(ctx, loginReq, "127.0.0.1", "TestAgent")
		require.Error(t, err)
		var appErr *sharedDomain.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, sharedDomain.CodeUnauthorized, appErr.Code())
		assert.Equal(t, "Invalid email or password", appErr.Message())
	})

	t.Run("Refresh Token Rotation", func(t *testing.T) {
		// Log in first to obtain fresh tokens
		loginReq := dto.LoginRequest{
			Email:    "bob@example.com",
			Password: "SecurePass123!",
		}
		loginResp, err := uc.Login(ctx, loginReq, "127.0.0.1", "TestAgent")
		require.NoError(t, err)

		rawRefreshToken := loginResp.RefreshToken

		// 1. Refresh using original token
		refreshResp, err := uc.RefreshToken(ctx, rawRefreshToken, "127.0.0.1", "TestAgent")
		require.NoError(t, err)
		assert.NotEmpty(t, refreshResp.AccessToken)
		assert.NotEmpty(t, refreshResp.RefreshToken)
		assert.NotEqual(t, rawRefreshToken, refreshResp.RefreshToken)

		// 2. Old token must now be revoked (single-use rotation invariant)
		_, err = uc.RefreshToken(ctx, rawRefreshToken, "127.0.0.1", "TestAgent")
		require.Error(t, err)
		var appErr *sharedDomain.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, sharedDomain.CodeUnauthorized, appErr.Code())

		// 3. New rotated token works
		rotateResp, err := uc.RefreshToken(ctx, refreshResp.RefreshToken, "127.0.0.1", "TestAgent")
		require.NoError(t, err)
		assert.NotEmpty(t, rotateResp.AccessToken)
	})

	t.Run("Logout Revokes Refresh Token", func(t *testing.T) {
		loginReq := dto.LoginRequest{
			Email:    "bob@example.com",
			Password: "SecurePass123!",
		}
		loginResp, err := uc.Login(ctx, loginReq, "127.0.0.1", "TestAgent")
		require.NoError(t, err)

		// Logout
		err = uc.Logout(ctx, loginResp.RefreshToken)
		require.NoError(t, err)

		// Attempting to refresh with logged-out token must fail
		_, err = uc.RefreshToken(ctx, loginResp.RefreshToken, "127.0.0.1", "TestAgent")
		require.Error(t, err)
	})
}
