package user_service

import "scale_models_hub/internal/repos/user_repo"

type UpdateInput struct {
	Username *string
	Phone    *string // nil = не менять; "" = очистить (NULL)
	City     *string // nil = не менять; "" = очистить (NULL)
}

type ChangePasswordInput struct {
	CurrentPassword string
	NewPassword     string
	ConfirmPassword string
}

type Stats struct {
	TotalModels   int64
	TotalUsers    int64 // только для глобальной статистики (админ)
	ByCategory    []user_repo.CategoryCount
	BySubcategory []user_repo.SubcategoryCount
	ByScale       []user_repo.ScaleCount
	ByYear        []user_repo.YearCount
}
