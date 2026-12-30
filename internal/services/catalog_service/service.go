package catalog_service

import (
	"scale_models_hub/internal/repos/category_repo"
	"scale_models_hub/internal/repos/manufacturer_repo"
	"scale_models_hub/internal/repos/marque_repo"
	"scale_models_hub/internal/repos/parameter_repo"
	"scale_models_hub/internal/repos/scale_repo"
	"scale_models_hub/internal/repos/subcategory_repo"
)

type CatalogService struct {
	categories    *category_repo.CategoryRepository
	subcategories *subcategory_repo.SubcatRepository
	parameters    *parameter_repo.ParametersRepository
	manufacturers *manufacturer_repo.ManufacturerRepository
	marques       *marque_repo.MarqueRepository
	scales        *scale_repo.ScaleRepository
}

func NewCatalogService(
	categories *category_repo.CategoryRepository,
	subcategories *subcategory_repo.SubcatRepository,
	parameters *parameter_repo.ParametersRepository,
	manufacturers *manufacturer_repo.ManufacturerRepository,
	marques *marque_repo.MarqueRepository,
	scales *scale_repo.ScaleRepository,
) *CatalogService {
	return &CatalogService{
		categories:    categories,
		subcategories: subcategories,
		parameters:    parameters,
		manufacturers: manufacturers,
		marques:       marques,
		scales:        scales,
	}
}
