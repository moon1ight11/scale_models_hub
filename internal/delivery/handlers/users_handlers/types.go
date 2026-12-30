package users_handlers

type updateRequest struct {
	Username *string `json:"username"`
	Phone    *string `json:"phone"`
	City     *string `json:"city"`
}
