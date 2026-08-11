package usecase

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"link-shortener/internal/config"
	authDomain "link-shortener/internal/features/auth/domain"
	"link-shortener/internal/features/auth/dto"
	userDomain "link-shortener/internal/features/users/domain"
	userDto "link-shortener/internal/features/users/dto"
	"link-shortener/internal/shared/auth"
	"link-shortener/internal/shared/crypto"
	"link-shortener/internal/shared/domain"
)

// AuthUseCase defines the contract for authentication operations.
type AuthUseCase interface {
	Register(ctx context.Context, req dto.RegisterRequest, clientIP, userAgent string) (*dto.AuthResponse, error)
	Login(ctx context.Context, req dto.LoginRequest, clientIP, userAgent string) (*dto.AuthResponse, error)
	RefreshToken(ctx context.Context, rawToken string, clientIP, userAgent string) (*dto.TokenResponse, error)
	Logout(ctx context.Context, rawToken string) error
}

type authUseCase struct {
	userRepo     userDomain.UserRepository
	authRepo     authDomain.AuthRepository
	tokenService auth.TokenService
	jwtCfg       config.JWTConfig
}

// NewAuthUseCase creates a new AuthUseCase.
func NewAuthUseCase(
	userRepo userDomain.UserRepository,
	authRepo authDomain.AuthRepository,
	tokenService auth.TokenService,
	jwtCfg config.JWTConfig,
) AuthUseCase {
	return &authUseCase{
		userRepo:     userRepo,
		authRepo:     authRepo,
		tokenService: tokenService,
		jwtCfg:       jwtCfg,
	}
}

// Register creates a new user account and generates initial auth tokens.
func (uc *authUseCase) Register(ctx context.Context, req dto.RegisterRequest, clientIP, userAgent string) (*dto.AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" {
		return nil, domain.NewValidationError("Email is required", nil)
	}

	exists, err := uc.userRepo.ExistsByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.NewConflictError("An account with this email address already exists")
	}

	passwordHash, err := crypto.HashPassword(req.Password)
	if err != nil {
		return nil, domain.NewValidationError(err.Error(), nil)
	}

	user := &userDomain.User{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: passwordHash,
		DisplayName:  strings.TrimSpace(req.DisplayName),
		Role:         userDomain.RoleUser,
		IsActive:     true,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}

	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	// Mint Access Token
	accessToken, exp, err := uc.tokenService.GenerateAccessToken(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, err
	}

	// Generate and Store Refresh Token
	rawRefreshToken, err := crypto.GenerateSecureToken(32)
	if err != nil {
		return nil, err
	}

	refreshTokenRecord := &authDomain.RefreshToken{
		ID:         uuid.New(),
		UserID:     user.ID,
		TokenHash:  crypto.HashToken(rawRefreshToken),
		DeviceInfo: userAgent,
		IPAddress:  clientIP,
		ExpiresAt:  time.Now().UTC().Add(uc.jwtCfg.RefreshExpiration),
		CreatedAt:  time.Now().UTC(),
	}

	if err := uc.authRepo.SaveRefreshToken(ctx, refreshTokenRecord); err != nil {
		return nil, err
	}

	return &dto.AuthResponse{
		User:         userDto.ToUserResponse(user),
		AccessToken:  accessToken,
		RefreshToken: rawRefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(time.Until(exp).Seconds()),
	}, nil
}

// Login authenticates a user by email and password.
func (uc *authUseCase) Login(ctx context.Context, req dto.LoginRequest, clientIP, userAgent string) (*dto.AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))

	user, err := uc.userRepo.GetByEmail(ctx, email)
	if err != nil {
		// Generic unauthorized error to prevent email enumeration
		return nil, domain.NewUnauthorizedError("Invalid email or password")
	}

	if !user.IsActive {
		return nil, domain.NewUnauthorizedError("This account has been deactivated")
	}

	if !crypto.CheckPassword(req.Password, user.PasswordHash) {
		return nil, domain.NewUnauthorizedError("Invalid email or password")
	}

	// Mint Access Token
	accessToken, exp, err := uc.tokenService.GenerateAccessToken(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, err
	}

	// Generate and Store Refresh Token
	rawRefreshToken, err := crypto.GenerateSecureToken(32)
	if err != nil {
		return nil, err
	}

	refreshTokenRecord := &authDomain.RefreshToken{
		ID:         uuid.New(),
		UserID:     user.ID,
		TokenHash:  crypto.HashToken(rawRefreshToken),
		DeviceInfo: userAgent,
		IPAddress:  clientIP,
		ExpiresAt:  time.Now().UTC().Add(uc.jwtCfg.RefreshExpiration),
		CreatedAt:  time.Now().UTC(),
	}

	if err := uc.authRepo.SaveRefreshToken(ctx, refreshTokenRecord); err != nil {
		return nil, err
	}

	return &dto.AuthResponse{
		User:         userDto.ToUserResponse(user),
		AccessToken:  accessToken,
		RefreshToken: rawRefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(time.Until(exp).Seconds()),
	}, nil
}

// RefreshToken implements single-use refresh token rotation.
func (uc *authUseCase) RefreshToken(ctx context.Context, rawToken string, clientIP, userAgent string) (*dto.TokenResponse, error) {
	cleanToken := strings.TrimSpace(rawToken)
	if cleanToken == "" {
		return nil, domain.NewUnauthorizedError("Refresh token is required")
	}

	tokenHash := crypto.HashToken(cleanToken)
	record, err := uc.authRepo.GetRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		return nil, domain.NewUnauthorizedError("Invalid or expired refresh token")
	}

	if !record.IsActive() {
		return nil, domain.NewUnauthorizedError("Refresh token has expired or been revoked")
	}

	// Invalidate the used refresh token immediately (Rotation principle)
	if err := uc.authRepo.RevokeRefreshToken(ctx, tokenHash); err != nil {
		return nil, err
	}

	// Fetch user associated with token
	user, err := uc.userRepo.GetByID(ctx, record.UserID)
	if err != nil {
		return nil, domain.NewUnauthorizedError("User account not found")
	}
	if !user.IsActive {
		return nil, domain.NewUnauthorizedError("User account is inactive")
	}

	// Mint new Access Token
	newAccessToken, exp, err := uc.tokenService.GenerateAccessToken(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, err
	}

	// Generate new Refresh Token
	newRawRefreshToken, err := crypto.GenerateSecureToken(32)
	if err != nil {
		return nil, err
	}

	newRecord := &authDomain.RefreshToken{
		ID:         uuid.New(),
		UserID:     user.ID,
		TokenHash:  crypto.HashToken(newRawRefreshToken),
		DeviceInfo: userAgent,
		IPAddress:  clientIP,
		ExpiresAt:  time.Now().UTC().Add(uc.jwtCfg.RefreshExpiration),
		CreatedAt:  time.Now().UTC(),
	}

	if err := uc.authRepo.SaveRefreshToken(ctx, newRecord); err != nil {
		return nil, err
	}

	return &dto.TokenResponse{
		AccessToken:  newAccessToken,
		RefreshToken: newRawRefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(time.Until(exp).Seconds()),
	}, nil
}

// Logout revokes the provided refresh token.
func (uc *authUseCase) Logout(ctx context.Context, rawToken string) error {
	cleanToken := strings.TrimSpace(rawToken)
	if cleanToken == "" {
		return nil
	}

	tokenHash := crypto.HashToken(cleanToken)
	return uc.authRepo.RevokeRefreshToken(ctx, tokenHash)
}
