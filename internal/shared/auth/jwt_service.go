package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"link-shortener/internal/config"
	"link-shortener/internal/shared/domain"
)

// Claims represents the decoded JWT payload.
type Claims struct {
	UserID uuid.UUID `json:"user_id"`
	Email  string    `json:"email"`
	Role   string    `json:"role"`
	jwt.RegisteredClaims
}

// TokenService defines the interface for minting and verifying JWT access tokens.
type TokenService interface {
	GenerateAccessToken(userID uuid.UUID, email, role string) (string, time.Time, error)
	ValidateAccessToken(tokenStr string) (*Claims, error)
}

// JWTService implements TokenService using HMAC-SHA256.
type JWTService struct {
	secret     []byte
	expiration time.Duration
	issuer     string
}

// NewJWTService creates a new JWTService.
func NewJWTService(cfg config.JWTConfig) *JWTService {
	return &JWTService{
		secret:     []byte(cfg.Secret),
		expiration: cfg.AccessExpiration,
		issuer:     cfg.Issuer,
	}
}

// GenerateAccessToken mints a new signed JWT access token.
func (j *JWTService) GenerateAccessToken(userID uuid.UUID, email, role string) (string, time.Time, error) {
	now := time.Now().UTC()
	expiresAt := now.Add(j.expiration)

	claims := Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.New().String(),
			Issuer:    j.issuer,
			Subject:   userID.String(),
			Audience:  jwt.ClaimStrings{"link-shortener-api"},
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(j.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("failed to sign access token: %w", err)
	}

	return tokenString, expiresAt, nil
}

// ValidateAccessToken parses and validates a JWT token string.
func (j *JWTService) ValidateAccessToken(tokenStr string) (*Claims, error) {
	if tokenStr == "" {
		return nil, domain.NewUnauthorizedError("Access token is missing")
	}

	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Strict check for expected HMAC signing algorithm
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return j.secret, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, domain.NewUnauthorizedError("Access token has expired")
		}
		return nil, domain.NewUnauthorizedError("Invalid or corrupted access token")
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, domain.NewUnauthorizedError("Invalid access token claims")
	}

	if claims.UserID == uuid.Nil {
		return nil, domain.NewUnauthorizedError("Token contains invalid user identity")
	}

	return claims, nil
}
