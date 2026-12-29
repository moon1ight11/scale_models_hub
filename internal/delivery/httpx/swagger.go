package httpx

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code    string         `json:"code" example:"VALIDATION_ERROR"`
	Message string         `json:"message" example:"Поле username обязательно"`
	Details map[string]any `json:"details,omitempty"`
}
