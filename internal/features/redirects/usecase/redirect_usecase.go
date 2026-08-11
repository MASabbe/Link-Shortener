package usecase

import (
	"context"
	"strings"
	"time"

	"link-shortener/internal/features/redirects/domain"
	urlDomain "link-shortener/internal/features/urls/domain"
	sharedDomain "link-shortener/internal/shared/domain"
	"link-shortener/internal/shared/infrastructure/logger"
)

// RedirectUseCase defines the business logic contract for resolving short URL redirections.
type RedirectUseCase interface {
	ResolveRedirect(ctx context.Context, shortCode string, meta domain.ClickEventMetadata) (string, error)
}

type redirectUseCase struct {
	repo      domain.RedirectRepository
	cache     domain.RedirectCache
	publisher domain.ClickEventPublisher
	log       *logger.Logger
}

// NewRedirectUseCase creates a new RedirectUseCase instance.
func NewRedirectUseCase(
	repo domain.RedirectRepository,
	cache domain.RedirectCache,
	publisher domain.ClickEventPublisher,
	log *logger.Logger,
) RedirectUseCase {
	if log == nil {
		log = logger.NewNop()
	}
	return &redirectUseCase{
		repo:      repo,
		cache:     cache,
		publisher: publisher,
		log:       log,
	}
}

// ResolveRedirect handles the hot-path resolution: cache lookup -> validation -> DB fallback -> cache population -> async analytics.
func (uc *redirectUseCase) ResolveRedirect(ctx context.Context, shortCode string, meta domain.ClickEventMetadata) (string, error) {
	cleanCode := strings.TrimSpace(shortCode)

	// 1. Fast format & reserved keyword validation
	if err := urlDomain.ValidateCustomAlias(cleanCode); err != nil {
		return "", err
	}

	// 2. Anti-stampede negative cache check
	if uc.cache != nil && uc.cache.IsNotFound(ctx, cleanCode) {
		return "", sharedDomain.NewNotFoundError("Short URL not found")
	}

	// 3. Cache-Aside Redis lookup (Hot Path)
	if uc.cache != nil {
		cached, err := uc.cache.Get(ctx, cleanCode)
		if err != nil {
			// Redis failure must NOT make redirect fail; log warning and fallback to DB
			uc.log.Warn("Redis cache error during redirect resolution, falling back to database", map[string]interface{}{
				"short_code": cleanCode,
				"error":      err.Error(),
			})
		} else if cached != nil {
			// Cache Hit: Validate status & expiration
			if !cached.IsActive {
				return "", sharedDomain.NewInactiveError("The requested short link has been disabled")
			}
			if cached.IsExpired() {
				return "", sharedDomain.NewExpiredError("The requested short link has expired")
			}

			// Asynchronously publish click event without blocking response
			uc.publishClickEvent(cached, cleanCode, meta)

			return cached.OriginalURL, nil
		}
	}

	// 4. Cache Miss / Fallback: Query PostgreSQL database
	dbURL, err := uc.repo.GetByShortCode(ctx, cleanCode)
	if err != nil {
		// If not found in DB, record negative cache to prevent cache stampedes
		if sharedDomain.IsNotFoundError(err) {
			if uc.cache != nil {
				_ = uc.cache.SetNotFound(ctx, cleanCode, 60*time.Second)
			}
		}
		return "", err
	}

	// 5. Database URL status & expiration validation
	if !dbURL.IsActive {
		return "", sharedDomain.NewInactiveError("The requested short link has been disabled")
	}
	if dbURL.IsExpired() {
		return "", sharedDomain.NewExpiredError("The requested short link has expired")
	}

	// 6. Populate Redis cache (best-effort)
	if uc.cache != nil {
		_ = uc.cache.Set(ctx, cleanCode, dbURL, 24*time.Hour)
	}

	// 7. Asynchronously publish click event without blocking response
	uc.publishClickEvent(dbURL, cleanCode, meta)

	return dbURL.OriginalURL, nil
}

func (uc *redirectUseCase) publishClickEvent(redirect *domain.CachedRedirect, shortCode string, meta domain.ClickEventMetadata) {
	if uc.publisher == nil {
		return
	}

	event := domain.ClickEvent{
		URLID:     redirect.ID,
		ShortCode: shortCode,
		IPAddress: meta.IPAddress,
		UserAgent: meta.UserAgent,
		Referer:   meta.Referer,
		ClickedAt: time.Now().UTC(),
	}

	// Publisher handles non-blocking enqueue internally
	_ = uc.publisher.Publish(context.Background(), event)
}
