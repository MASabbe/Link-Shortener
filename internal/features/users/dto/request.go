package dto

// UpdateProfileRequest represents the payload to update user profile information.
type UpdateProfileRequest struct {
	DisplayName string `json:"display_name" binding:"required,min=2,max=100"`
}
