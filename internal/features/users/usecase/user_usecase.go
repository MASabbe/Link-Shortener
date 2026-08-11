package usecase

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"link-shortener/internal/features/users/domain"
	"link-shortener/internal/features/users/dto"
	sharedDomain "link-shortener/internal/shared/domain"
)

// UserUseCase defines user profile business logic methods.
type UserUseCase interface {
	GetProfile(ctx context.Context, userID uuid.UUID) (*dto.UserResponse, error)
	UpdateProfile(ctx context.Context, userID uuid.UUID, req dto.UpdateProfileRequest) (*dto.UserResponse, error)
}

type userUseCase struct {
	userRepo domain.UserRepository
}

// NewUserUseCase initializes the UserUseCase.
func NewUserUseCase(userRepo domain.UserRepository) UserUseCase {
	return &userUseCase{
		userRepo: userRepo,
	}
}

// GetProfile fetches user profile by user UUID.
func (uc *userUseCase) GetProfile(ctx context.Context, userID uuid.UUID) (*dto.UserResponse, error) {
	if userID == uuid.Nil {
		return nil, sharedDomain.NewUnauthorizedError("Invalid user identity")
	}

	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	resp := dto.ToUserResponse(user)
	return &resp, nil
}

// UpdateProfile modifies the user's display name.
func (uc *userUseCase) UpdateProfile(ctx context.Context, userID uuid.UUID, req dto.UpdateProfileRequest) (*dto.UserResponse, error) {
	if userID == uuid.Nil {
		return nil, sharedDomain.NewUnauthorizedError("Invalid user identity")
	}

	cleanName := strings.TrimSpace(req.DisplayName)
	if len(cleanName) < 2 || len(cleanName) > 100 {
		return nil, sharedDomain.NewValidationError("Display name must be between 2 and 100 characters", nil)
	}

	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	user.DisplayName = cleanName
	if err := uc.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	resp := dto.ToUserResponse(user)
	return &resp, nil
}
