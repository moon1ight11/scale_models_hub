package auth_handlers

type registerRequest struct {
	Username        string  `json:"username" binding:"required"`
	Phone           *string `json:"phone"`
	City            *string `json:"city"`
	Password        string  `json:"password" binding:"required"`
	ConfirmPassword string  `json:"confirm_password" binding:"required"`
}

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}
