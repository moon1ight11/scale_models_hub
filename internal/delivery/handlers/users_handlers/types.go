package users_handlers

type updateRequest struct {
	Username *string `json:"username"`
	Phone    *string `json:"phone"`
	City     *string `json:"city"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required"`
	ConfirmPassword string `json:"confirm_password" binding:"required"`
}
