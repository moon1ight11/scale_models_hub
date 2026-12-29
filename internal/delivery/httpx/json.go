package httpx

import (
	"scale_models_hub/internal/models"
	"scale_models_hub/internal/repos/model_repo"
)

func UserJSON(u models.User) map[string]any {
	return map[string]any{
		"id":         u.ID,
		"username":   u.Username,
		"phone":      u.Phone,
		"city":       u.City,
		"role":       u.Role,
		"created_at": u.CreatedAt,
	}
}

func CategoryJSON(c models.Category) map[string]any {
	return map[string]any{
		"id":         c.ID,
		"name":       c.Name,
		"slug":       c.Slug,
		"created_at": c.CreatedAt,
	}
}

func SubcategoryJSON(s models.Subcategory) map[string]any {
	return map[string]any{
		"id":          s.ID,
		"category_id": s.CategoryID,
		"name":        s.Name,
		"slug":        s.Slug,
		"created_at":  s.CreatedAt,
	}
}

func ParameterJSON(p models.ParameterDef) map[string]any {
	return map[string]any{
		"id":             p.ID,
		"subcategory_id": p.SubcategoryID,
		"name":           p.Name,
		"type":           p.Type,
		"options":        p.Options,
		"unit":           p.Unit,
		"is_filterable":  p.IsFilterable,
		"is_required":    p.IsRequired,
		"sort_order":     p.SortOrder,
	}
}

func BrandJSON(b models.Brand) map[string]any {
	return map[string]any{
		"id":          b.ID,
		"category_id": b.CategoryID,
		"name":        b.Name,
		"country":     b.Country,
	}
}

func ScaleJSON(s models.Scale) map[string]any {
	return map[string]any{
		"id":    s.ID,
		"value": s.Value,
	}
}

func ImageJSON(im models.ModelImage) map[string]any {
	return map[string]any{
		"id":         im.ID,
		"file_path":  im.FilePath,
		"sort_order": im.SortOrder,
	}
}

func ModelWithRefsJSON(m model_repo.ModelWithRefs) map[string]any {
	imgs := make([]map[string]any, 0, len(m.Images))
	for _, im := range m.Images {
		imgs = append(imgs, ImageJSON(im))
	}
	return map[string]any{
		"id":          m.Model.ID,
		"name":        m.Model.Name,
		"description": m.Model.Description,
		"category": map[string]any{
			"id":   m.CategoryID,
			"name": m.CategoryName,
			"slug": m.CategorySlug,
		},
		"subcategory": map[string]any{
			"id":   m.SubcategoryID,
			"name": m.SubcategoryName,
			"slug": m.SubcategorySlug,
		},
		"brand": map[string]any{
			"id":      m.BrandID,
			"name":    m.BrandName,
			"country": m.BrandCountry,
		},
		"scale": map[string]any{
			"id":    m.ScaleID,
			"value": m.ScaleValue,
		},
		"parameters": m.Model.Parameters,
		"images":     imgs,
		"owner": map[string]any{
			"id":       m.OwnerID,
			"username": m.OwnerUsername,
			"city":     m.OwnerCity,
		},
		"created_at": m.Model.CreatedAt,
		"updated_at": m.Model.UpdatedAt,
	}
}
