package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"link-shortener/internal/features/users/domain"
	"link-shortener/internal/features/users/dto"
	sharedDomain "link-shortener/internal/shared/domain"
)

type mockUserRepo struct {
	users map[uuid.UUID]*domain.User
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{users: make(map[uuid.UUID]*domain.User)}
}

func (m *mockUserRepo) Create(ctx context.Context, user *domain.User) error {
	m.users[user.ID] = user
	return nil
}

func (m *mockUserRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	u, exists := m.users[id]
	if !exists {
		return nil, sharedDomain.NewNotFoundError("User not found")
	}
	return u, nil
}

func (m *mockUserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	for _, u := range m.users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, sharedDomain.NewNotFoundError("User not found")
}

func (m *mockUserRepo) Update(ctx context.Context, user *domain.User) error {
	if _, exists := m.users[user.ID]; !exists {
		return sharedDomain.NewNotFoundError("User not found")
	}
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

func TestUserUseCase(t *testing.T) {
	repo := newMockUserRepo()
	uc := NewUserUseCase(repo)
	ctx := context.Background()

	testUser := &domain.User{
		ID:          uuid.New(),
		Email:       "alice@example.com",
		DisplayName: "Alice Smith",
		Role:        domain.RoleUser,
		IsActive:    true,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
	require.NoError(t, repo.Create(ctx, testUser))

	t.Run("GetProfile Success", func(t *testing.T) {
		profile, err := uc.GetProfile(ctx, testUser.ID)
		require.NoError(t, err)
		assert.Equal(t, testUser.ID, profile.ID)
		assert.Equal(t, testUser.Email, profile.Email)
		assert.Equal(t, "Alice Smith", profile.DisplayName)
	})

	t.Run("GetProfile Not Found", func(t *testing.T) {
		_, err := uc.GetProfile(ctx, uuid.New())
		require.Error(t, err)
		var appErr *sharedDomain.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, sharedDomain.CodeNotFound, appErr.Code())
	})

	t.Run("UpdateProfile Success", func(t *testing.T) {
		req := dto.UpdateProfileRequest{
			DisplayName: "Alice Johnson",
		}
		updated, err := uc.UpdateProfile(ctx, testUser.ID, req)
		require.NoError(t, err)
		assert.Equal(t, "Alice Johnson", updated.DisplayName)

		// Verify persisted in repo
		persisted, err := repo.GetByID(ctx, testUser.ID)
		require.NoError(t, err)
		assert.Equal(t, "Alice Johnson", persisted.DisplayName)
	})

	t.Run("UpdateProfile Validation Failure (Too Short)", func(t *testing.T) {
		req := dto.UpdateProfileRequest{
			DisplayName: "A",
		}
		_, err := uc.UpdateProfile(ctx, testUser.ID, req)
		require.Error(t, err)
		var appErr *sharedDomain.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, sharedDomain.CodeInvalidInput, appErr.Code())
	})
}
