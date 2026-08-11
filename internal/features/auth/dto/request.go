package dto

// RegisterRequest represents the payload required to register a new user.
type RegisterRequest struct {
	Email       string `json:"email" binding:"required,email"`
	Password    string `json:"password" binding:"required,min=8,max=72"`
	DisplayName string `json:"display_name" binding:"omitempty,min=2,max=100"`
}

// LoginRequest represents the credentials required to log in.
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// RefreshTokenRequest represents the payload for refreshing access tokens.
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// LogoutRequest represents the payload for token revocation.
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}
