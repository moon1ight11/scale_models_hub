package auth_service

type RegisterInput struct {
	Username        string
	Phone           *string
	City            *string
	Password        string
	ConfirmPassword string
}

type LoginInput struct {
	Username string
	Password string
}
