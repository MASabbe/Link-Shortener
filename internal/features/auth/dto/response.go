package dto

import (
	userDto "link-shortener/internal/features/users/dto"
)

// AuthResponse represents the response containing user details and issued tokens.
type AuthResponse struct {
	User         userDto.UserResponse `json:"user"`
	AccessToken  string               `json:"access_token"`
	RefreshToken string               `json:"refresh_token"`
	TokenType    string               `json:"token_type"`
	ExpiresIn    int64                `json:"expires_in"` // expiration in seconds
}

// TokenResponse represents the response for token refresh requests.
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"` // expiration in seconds
}
