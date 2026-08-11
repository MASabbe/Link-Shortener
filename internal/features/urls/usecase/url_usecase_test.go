package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"link-shortener/internal/config"
	"link-shortener/internal/features/urls/domain"
	"link-shortener/internal/features/urls/dto"
	"link-shortener/internal/features/urls/service"
	sharedDomain "link-shortener/internal/shared/domain"
)

type mockURLRepo struct {
	urls map[uuid.UUID]*domain.ShortURL
}

func newMockURLRepo() *mockURLRepo {
	return &mockURLRepo{urls: make(map[uuid.UUID]*domain.ShortURL)}
}

func (m *mockURLRepo) Create(ctx context.Context, u *domain.ShortURL) error {
	m.urls[u.ID] = u
	return nil
}

func (m *mockURLRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.ShortURL, error) {
	u, exists := m.urls[id]
	if !exists || u.DeletedAt != nil {
		return nil, sharedDomain.NewNotFoundError("URL not found")
	}
	return u, nil
}

func (m *mockURLRepo) GetByShortCode(ctx context.Context, shortCode string) (*domain.ShortURL, error) {
	for _, u := range m.urls {
		if u.ShortCode == shortCode && u.DeletedAt == nil {
			return u, nil
		}
	}
	return nil, sharedDomain.NewNotFoundError("URL not found")
}

func (m *mockURLRepo) ListByUserID(ctx context.Context, userID uuid.UUID, limit, offset int, search string) ([]*domain.ShortURL, int64, error) {
	var list []*domain.ShortURL
	for _, u := range m.urls {
		if u.UserID != nil && *u.UserID == userID && u.DeletedAt == nil {
			list = append(list, u)
		}
	}
	return list, int64(len(list)), nil
}

func (m *mockURLRepo) Update(ctx context.Context, u *domain.ShortURL) error {
	m.urls[u.ID] = u
	return nil
}

func (m *mockURLRepo) Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	u, exists := m.urls[id]
	if !exists || u.DeletedAt != nil {
		return sharedDomain.NewNotFoundError("URL not found")
	}
	now := time.Now().UTC()
	u.DeletedAt = &now
	return nil
}

func (m *mockURLRepo) ExistsByShortCode(ctx context.Context, shortCode string) (bool, error) {
	for _, u := range m.urls {
		if u.ShortCode == shortCode && u.DeletedAt == nil {
			return true, nil
		}
	}
	return false, nil
}

type mockURLCache struct {
	cached    map[string]*domain.CachedURL
	deleted   []string
	notFounds map[string]bool
}

func newMockURLCache() *mockURLCache {
	return &mockURLCache{
		cached:    make(map[string]*domain.CachedURL),
		notFounds: make(map[string]bool),
	}
}

func (m *mockURLCache) Get(ctx context.Context, shortCode string) (*domain.CachedURL, error) {
	c, exists := m.cached[shortCode]
	if !exists {
		return nil, nil
	}
	return c, nil
}

func (m *mockURLCache) Set(ctx context.Context, u *domain.ShortURL, ttl time.Duration) error {
	m.cached[u.ShortCode] = &domain.CachedURL{
		ID:          u.ID,
		OriginalURL: u.OriginalURL,
		IsActive:    u.IsActive,
		ExpiresAt:   u.ExpiresAt,
	}
	return nil
}

func (m *mockURLCache) Delete(ctx context.Context, shortCode string) error {
	delete(m.cached, shortCode)
	m.deleted = append(m.deleted, shortCode)
	return nil
}

func (m *mockURLCache) SetNotFound(ctx context.Context, shortCode string, ttl time.Duration) error {
	m.notFounds[shortCode] = true
	return nil
}

func (m *mockURLCache) IsNotFound(ctx context.Context, shortCode string) bool {
	return m.notFounds[shortCode]
}

func TestURLUseCase(t *testing.T) {
	urlRepo := newMockURLRepo()
	urlCache := newMockURLCache()
	generator := service.NewBase62Generator()
	appCfg := config.AppConfig{
		BaseURL: "https://sho.rt",
	}

	uc := NewURLUseCase(urlRepo, urlCache, generator, appCfg)
	ctx := context.Background()
	userID := uuid.New()

	t.Run("Create Short URL with auto-generated code", func(t *testing.T) {
		req := dto.CreateShortURLRequest{
			OriginalURL: "https://golang.org/doc/effective_go",
			Title:       "Effective Go",
		}
		resp, err := uc.Create(ctx, &userID, req)
		require.NoError(t, err)
		assert.NotEmpty(t, resp.ShortCode)
		assert.Equal(t, "https://sho.rt/"+resp.ShortCode, resp.ShortURL)
		assert.Equal(t, "https://golang.org/doc/effective_go", resp.OriginalURL)
		assert.Equal(t, "Effective Go", resp.Title)
		assert.False(t, resp.IsCustom)
		assert.True(t, resp.IsActive)

		// Verify pre-warmed cache
		cached, err := urlCache.Get(ctx, resp.ShortCode)
		require.NoError(t, err)
		require.NotNil(t, cached)
		assert.Equal(t, resp.OriginalURL, cached.OriginalURL)
	})

	t.Run("Create Short URL with custom alias", func(t *testing.T) {
		req := dto.CreateShortURLRequest{
			OriginalURL: "https://github.com/gin-gonic/gin",
			CustomAlias: "my-gin-repo",
			Title:       "Gin Framework",
		}
		resp, err := uc.Create(ctx, &userID, req)
		require.NoError(t, err)
		assert.Equal(t, "my-gin-repo", resp.ShortCode)
		assert.Equal(t, "https://sho.rt/my-gin-repo", resp.ShortURL)
		assert.True(t, resp.IsCustom)
	})

	t.Run("Create Short URL with duplicate custom alias fails", func(t *testing.T) {
		req := dto.CreateShortURLRequest{
			OriginalURL: "https://another-url.com",
			CustomAlias: "my-gin-repo",
		}
		_, err := uc.Create(ctx, &userID, req)
		require.Error(t, err)
		var appErr *sharedDomain.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, sharedDomain.CodeConflict, appErr.Code())
	})

	t.Run("Create Short URL with reserved alias fails", func(t *testing.T) {
		req := dto.CreateShortURLRequest{
			OriginalURL: "https://example.com",
			CustomAlias: "admin",
		}
		_, err := uc.Create(ctx, &userID, req)
		require.Error(t, err)
		var appErr *sharedDomain.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, sharedDomain.CodeInvalidInput, appErr.Code())
	})

	t.Run("Create Short URL with SSRF destination fails", func(t *testing.T) {
		req := dto.CreateShortURLRequest{
			OriginalURL: "http://169.254.169.254/latest/meta-data/",
		}
		_, err := uc.Create(ctx, &userID, req)
		require.Error(t, err)
		var appErr *sharedDomain.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, sharedDomain.CodeSSRFBlocked, appErr.Code())
	})

	t.Run("Create Short URL with past expiration fails", func(t *testing.T) {
		past := time.Now().UTC().Add(-1 * time.Hour)
		req := dto.CreateShortURLRequest{
			OriginalURL: "https://example.com",
			ExpiresAt:   &past,
		}
		_, err := uc.Create(ctx, &userID, req)
		require.Error(t, err)
		var appErr *sharedDomain.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, sharedDomain.CodeInvalidInput, appErr.Code())
	})

	t.Run("Get URL Detail and Ownership Check", func(t *testing.T) {
		req := dto.CreateShortURLRequest{
			OriginalURL: "https://example.com/details-test",
		}
		created, err := uc.Create(ctx, &userID, req)
		require.NoError(t, err)

		// Owner succeeds
		detail, err := uc.GetByID(ctx, created.ID, userID)
		require.NoError(t, err)
		assert.Equal(t, created.ID, detail.ID)

		// Non-owner gets Forbidden
		otherUserID := uuid.New()
		_, err = uc.GetByID(ctx, created.ID, otherUserID)
		require.Error(t, err)
		var appErr *sharedDomain.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, sharedDomain.CodeForbidden, appErr.Code())
	})

	t.Run("Update URL & Invalidate Redis Cache", func(t *testing.T) {
		req := dto.CreateShortURLRequest{
			OriginalURL: "https://example.com/old-destination",
			CustomAlias: "update-test-alias",
		}
		created, err := uc.Create(ctx, &userID, req)
		require.NoError(t, err)

		newDest := "https://example.com/new-destination"
		newTitle := "Updated Title"
		isActive := false
		updateReq := dto.UpdateShortURLRequest{
			OriginalURL: &newDest,
			Title:       &newTitle,
			IsActive:    &isActive,
		}

		updated, err := uc.Update(ctx, created.ID, userID, updateReq)
		require.NoError(t, err)
		assert.Equal(t, newDest, updated.OriginalURL)
		assert.Equal(t, "Updated Title", updated.Title)
		assert.False(t, updated.IsActive)

		// Check cache was deleted
		assert.Contains(t, urlCache.deleted, "update-test-alias")
	})

	t.Run("Delete URL & Invalidate Redis Cache", func(t *testing.T) {
		req := dto.CreateShortURLRequest{
			OriginalURL: "https://example.com/to-be-deleted",
			CustomAlias: "delete-test-alias",
		}
		created, err := uc.Create(ctx, &userID, req)
		require.NoError(t, err)

		err = uc.Delete(ctx, created.ID, userID)
		require.NoError(t, err)

		// Deleted URL cannot be fetched
		_, err = uc.GetByID(ctx, created.ID, userID)
		require.Error(t, err)

		// Check cache was deleted
		assert.Contains(t, urlCache.deleted, "delete-test-alias")
	})
}
