package usecase

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"link-shortener/internal/config"
	"link-shortener/internal/features/urls/domain"
	"link-shortener/internal/features/urls/dto"
	sharedDomain "link-shortener/internal/shared/domain"
	"link-shortener/internal/shared/domain/valueobjects"
)

// URLUseCase defines business operations for managing shortened URLs.
type URLUseCase interface {
	Create(ctx context.Context, userID *uuid.UUID, req dto.CreateShortURLRequest) (*dto.ShortURLResponse, error)
	GetByID(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*dto.ShortURLResponse, error)
	ListByUser(ctx context.Context, userID uuid.UUID, query dto.ListURLsQuery) (*dto.PaginatedURLResponse, error)
	Update(ctx context.Context, id uuid.UUID, userID uuid.UUID, req dto.UpdateShortURLRequest) (*dto.ShortURLResponse, error)
	Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
}

type urlUseCase struct {
	urlRepo   domain.URLRepository
	urlCache  domain.URLCache
	generator domain.ShortCodeGenerator
	appCfg    config.AppConfig
}

// NewURLUseCase creates a new URLUseCase.
func NewURLUseCase(
	urlRepo domain.URLRepository,
	urlCache domain.URLCache,
	generator domain.ShortCodeGenerator,
	appCfg config.AppConfig,
) URLUseCase {
	return &urlUseCase{
		urlRepo:   urlRepo,
		urlCache:  urlCache,
		generator: generator,
		appCfg:    appCfg,
	}
}

// Create validates destination URL, handles custom alias or collision-safe code generation, and persists the short link.
func (uc *urlUseCase) Create(ctx context.Context, userID *uuid.UUID, req dto.CreateShortURLRequest) (*dto.ShortURLResponse, error) {
	// 1. Validate destination URL (Syntax, Scheme, Length, SSRF Prevention)
	cleanDestURL, err := valueobjects.ValidateDestinationURL(req.OriginalURL)
	if err != nil {
		return nil, err
	}

	// 2. Validate expiration if provided
	if req.ExpiresAt != nil {
		if time.Now().UTC().After(*req.ExpiresAt) {
			return nil, sharedDomain.NewValidationError("Expiration date must be in the future", nil)
		}
	}

	var shortCode string
	var isCustom bool

	customAlias := strings.TrimSpace(req.CustomAlias)
	if customAlias != "" {
		// Custom alias flow
		if err := domain.ValidateCustomAlias(customAlias); err != nil {
			return nil, err
		}

		exists, err := uc.urlRepo.ExistsByShortCode(ctx, customAlias)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, sharedDomain.NewConflictError(fmt.Sprintf("Custom alias '%s' is already in use", customAlias))
		}

		shortCode = customAlias
		isCustom = true
	} else {
		// Collision-resistant automatic generation
		const maxRetries = 3
		generated := false

		for attempt := 0; attempt < maxRetries; attempt++ {
			code, err := uc.generator.Generate(0) // Default length
			if err != nil {
				return nil, fmt.Errorf("failed to generate short code: %w", err)
			}

			// Reject if randomly generated code happens to collide with reserved keyword
			if domain.IsReservedAlias(code) {
				continue
			}

			exists, err := uc.urlRepo.ExistsByShortCode(ctx, code)
			if err != nil {
				return nil, err
			}
			if !exists {
				shortCode = code
				generated = true
				break
			}
		}

		if !generated {
			return nil, sharedDomain.NewInternalError(fmt.Errorf("failed to generate a unique short code after %d attempts", maxRetries))
		}
	}

	shortURL := &domain.ShortURL{
		ID:          uuid.New(),
		UserID:      userID,
		OriginalURL: cleanDestURL,
		ShortCode:   shortCode,
		Title:       strings.TrimSpace(req.Title),
		IsCustom:    isCustom,
		IsActive:    true,
		ClicksCount: 0,
		ExpiresAt:   req.ExpiresAt,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	if err := uc.urlRepo.Create(ctx, shortURL); err != nil {
		return nil, err
	}

	// Pre-warm Redis cache
	if uc.urlCache != nil {
		_ = uc.urlCache.Set(ctx, shortURL, 0)
	}

	resp := dto.ToShortURLResponse(shortURL, uc.appCfg.BaseURL)
	return &resp, nil
}

// GetByID retrieves a short URL and verifies ownership.
func (uc *urlUseCase) GetByID(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*dto.ShortURLResponse, error) {
	shortURL, err := uc.urlRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Ownership verification
	if shortURL.UserID == nil || *shortURL.UserID != userID {
		return nil, sharedDomain.NewForbiddenError("You do not have permission to view this URL")
	}

	resp := dto.ToShortURLResponse(shortURL, uc.appCfg.BaseURL)
	return &resp, nil
}

// ListByUser retrieves paginated URLs created by the authenticated user.
func (uc *urlUseCase) ListByUser(ctx context.Context, userID uuid.UUID, query dto.ListURLsQuery) (*dto.PaginatedURLResponse, error) {
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PerPage <= 0 || query.PerPage > 100 {
		query.PerPage = 20
	}
	offset := (query.Page - 1) * query.PerPage

	urls, totalCount, err := uc.urlRepo.ListByUserID(ctx, userID, query.PerPage, offset, query.Search)
	if err != nil {
		return nil, err
	}

	respList := dto.ToShortURLResponseList(urls, uc.appCfg.BaseURL)
	meta := sharedDomain.NewPaginationMetadata(query.Page, query.PerPage, totalCount)

	return &dto.PaginatedURLResponse{
		URLs:       respList,
		Pagination: meta,
	}, nil
}

// Update modifies destination URL, title, expiration, or active state with cache invalidation.
func (uc *urlUseCase) Update(ctx context.Context, id uuid.UUID, userID uuid.UUID, req dto.UpdateShortURLRequest) (*dto.ShortURLResponse, error) {
	shortURL, err := uc.urlRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Ownership verification
	if shortURL.UserID == nil || *shortURL.UserID != userID {
		return nil, sharedDomain.NewForbiddenError("You do not have permission to modify this URL")
	}

	// Apply partial updates
	if req.OriginalURL != nil {
		cleanDest, err := valueobjects.ValidateDestinationURL(*req.OriginalURL)
		if err != nil {
			return nil, err
		}
		shortURL.OriginalURL = cleanDest
	}

	if req.Title != nil {
		shortURL.Title = strings.TrimSpace(*req.Title)
	}

	if req.IsActive != nil {
		shortURL.IsActive = *req.IsActive
	}

	if req.ExpiresAt != nil {
		if time.Now().UTC().After(*req.ExpiresAt) {
			return nil, sharedDomain.NewValidationError("Expiration date must be in the future", nil)
		}
		shortURL.ExpiresAt = req.ExpiresAt
	}

	if err := uc.urlRepo.Update(ctx, shortURL); err != nil {
		return nil, err
	}

	// Invalidate stale cache in Redis
	if uc.urlCache != nil {
		_ = uc.urlCache.Delete(ctx, shortURL.ShortCode)
		if shortURL.CanRedirect() {
			_ = uc.urlCache.Set(ctx, shortURL, 0)
		}
	}

	resp := dto.ToShortURLResponse(shortURL, uc.appCfg.BaseURL)
	return &resp, nil
}

// Delete soft-deletes a URL and evicts it from Redis cache.
func (uc *urlUseCase) Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	shortURL, err := uc.urlRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Ownership verification
	if shortURL.UserID == nil || *shortURL.UserID != userID {
		return sharedDomain.NewForbiddenError("You do not have permission to delete this URL")
	}

	if err := uc.urlRepo.Delete(ctx, id, userID); err != nil {
		return err
	}

	// Evict from Redis cache so subsequent redirects do not resolve
	if uc.urlCache != nil {
		_ = uc.urlCache.Delete(ctx, shortURL.ShortCode)
	}

	return nil
}
