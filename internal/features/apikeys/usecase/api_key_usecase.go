package usecase

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"link-shortener/internal/features/apikeys/domain"
	"link-shortener/internal/features/apikeys/dto"
	sharedDomain "link-shortener/internal/shared/domain"
)

// APIKeyUseCase defines business logic for programmatic API key lifecycle and validation.
type APIKeyUseCase interface {
	CreateAPIKey(ctx context.Context, userID uuid.UUID, req dto.CreateAPIKeyRequest) (*dto.CreateAPIKeyResponse, error)
	ListAPIKeys(ctx context.Context, userID uuid.UUID) ([]dto.APIKeyResponse, error)
	RevokeAPIKey(ctx context.Context, id, userID uuid.UUID) error
	ValidateKey(ctx context.Context, rawKey string) (*domain.APIKey, error)
	TouchKeyUsage(ctx context.Context, id uuid.UUID)
}

type apiKeyUseCase struct {
	repo domain.APIKeyRepository
}

// NewAPIKeyUseCase creates a new APIKeyUseCase.
func NewAPIKeyUseCase(repo domain.APIKeyRepository) APIKeyUseCase {
	return &apiKeyUseCase{repo: repo}
}

// CreateAPIKey generates a new cryptographically secure API key and persists its hash.
func (uc *apiKeyUseCase) CreateAPIKey(ctx context.Context, userID uuid.UUID, req dto.CreateAPIKeyRequest) (*dto.CreateAPIKeyResponse, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, sharedDomain.NewValidationError("API key name cannot be empty", nil)
	}

	if req.ExpiresAt != nil && req.ExpiresAt.Before(time.Now().UTC()) {
		return nil, sharedDomain.NewValidationError("Expiration date must be in the future", nil)
	}

	generated, err := domain.GenerateAPIKey(name, userID, req.Scopes, req.ExpiresAt)
	if err != nil {
		return nil, sharedDomain.NewInternalError(err)
	}

	if err := uc.repo.Create(ctx, generated.Key); err != nil {
		return nil, sharedDomain.NewInternalError(err)
	}

	resp := dto.ToCreateAPIKeyResponse(generated)
	return &resp, nil
}

// ListAPIKeys returns all API keys belonging to the user.
func (uc *apiKeyUseCase) ListAPIKeys(ctx context.Context, userID uuid.UUID) ([]dto.APIKeyResponse, error) {
	keys, err := uc.repo.ListByUserID(ctx, userID)
	if err != nil {
		return nil, sharedDomain.NewInternalError(err)
	}
	return dto.ToAPIKeyResponseList(keys), nil
}

// RevokeAPIKey deactivates an existing API key.
func (uc *apiKeyUseCase) RevokeAPIKey(ctx context.Context, id, userID uuid.UUID) error {
	return uc.repo.Revoke(ctx, id, userID)
}

// ValidateKey securely verifies a raw API key using its SHA-256 hash and checks expiration.
func (uc *apiKeyUseCase) ValidateKey(ctx context.Context, rawKey string) (*domain.APIKey, error) {
	rawKey = strings.TrimSpace(rawKey)
	if !strings.HasPrefix(rawKey, domain.APIKeyPrefixLive) {
		return nil, sharedDomain.NewUnauthorizedError("Invalid API key format")
	}

	keyHash := domain.HashKey(rawKey)
	apiKey, err := uc.repo.GetByHash(ctx, keyHash)
	if err != nil {
		return nil, err
	}

	if !apiKey.IsValid() {
		return nil, sharedDomain.NewUnauthorizedError("API key is inactive or has expired")
	}

	return apiKey, nil
}

// TouchKeyUsage asynchronously triggers last_used_at update.
func (uc *apiKeyUseCase) TouchKeyUsage(ctx context.Context, id uuid.UUID) {
	go func() {
		touchCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = uc.repo.TouchLastUsed(touchCtx, id)
	}()
}
