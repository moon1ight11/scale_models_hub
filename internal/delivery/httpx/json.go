package httpx

import (
	"scale_models_hub/internal/models"
	"scale_models_hub/internal/repos/model_repo"
	"scale_models_hub/internal/services/user_service"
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

func ManufacturerJSON(m models.Manufacturer) map[string]any {
	return map[string]any{
		"id":          m.ID,
		"category_id": m.CategoryID,
		"name":        m.Name,
		"country":     m.Country,
	}
}

func MarqueJSON(m models.Marque) map[string]any {
	return map[string]any{
		"id":          m.ID,
		"category_id": m.CategoryID,
		"name":        m.Name,
	}
}

func ScaleJSON(s models.Scale) map[string]any {
	return map[string]any{
		"id":    s.ID,
		"value": s.Value,
		"ratio": s.Ratio,
		"color": s.Color,
	}
}

func ImageJSON(im models.ModelImage) map[string]any {
	return map[string]any{
		"id":         im.ID,
		"file_path":  im.FilePath,
		"sort_order": im.SortOrder,
	}
}

func UserStatsJSON(st user_service.Stats) map[string]any {
	byCat := make([]map[string]any, 0, len(st.ByCategory))
	for _, x := range st.ByCategory {
		byCat = append(byCat, map[string]any{
			"category_id":   x.CategoryID,
			"category_name": x.CategoryName,
			"count":         x.Count,
		})
	}
	bySub := make([]map[string]any, 0, len(st.BySubcategory))
	for _, x := range st.BySubcategory {
		bySub = append(bySub, map[string]any{
			"subcategory_id":   x.SubcategoryID,
			"subcategory_name": x.SubcategoryName,
			"category_name":    x.CategoryName,
			"count":            x.Count,
		})
	}
	byScale := make([]map[string]any, 0, len(st.ByScale))
	for _, x := range st.ByScale {
		byScale = append(byScale, map[string]any{
			"scale_id":    x.ScaleID,
			"scale_value": x.ScaleValue,
			"count":       x.Count,
		})
	}
	byYear := make([]map[string]any, 0, len(st.ByYear))
	for _, x := range st.ByYear {
		byYear = append(byYear, map[string]any{
			"year":  x.Year,
			"count": x.Count,
		})
	}

	return map[string]any{
		"total_models":   st.TotalModels,
		"total_users":    st.TotalUsers,
		"by_category":    byCat,
		"by_subcategory": bySub,
		"by_scale":       byScale,
		"by_year":        byYear,
	}
}

func ModelWithRefsJSON(m model_repo.ModelWithRefs) map[string]any {
	imgs := make([]map[string]any, 0, len(m.Images))
	for _, im := range m.Images {
		imgs = append(imgs, ImageJSON(im))
	}

	var marque any
	if m.MarqueID != nil {
		name := ""
		if m.MarqueName != nil {
			name = *m.MarqueName
		}
		marque = map[string]any{"id": *m.MarqueID, "name": name}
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
		"manufacturer": map[string]any{
			"id":      m.ManufacturerID,
			"name":    m.ManufacturerName,
			"country": m.ManufacturerCountry,
		},
		"marque": marque,
		"scale": map[string]any{
			"id":    m.ScaleID,
			"value": m.ScaleValue,
			"ratio": m.ScaleRatio,
			"color": m.ScaleColor,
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
