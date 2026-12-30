package models_handlers

import (
	"scale_models_hub/internal/apperr"
	"scale_models_hub/internal/delivery/httpx"
	"scale_models_hub/internal/repos/model_repo"
	"scale_models_hub/pkg/logger"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func ParseListFilter(c *gin.Context, log *logger.Logger, forceUserID *int64) (model_repo.ListFilter, bool) {
	page, limit, ok := httpx.ParsePagination(c, log)
	if !ok {
		return model_repo.ListFilter{}, false
	}
	f := model_repo.ListFilter{
		Page:   page,
		Limit:  limit,
		Sort:   c.Query("sort"),
		Search: strings.TrimSpace(c.Query("search")),
	}

	if v, ok := httpx.ParseQueryID(c, log, "category_id"); !ok {
		return model_repo.ListFilter{}, false
	} else {
		f.CategoryID = v
	}
	if v, ok := httpx.ParseQueryID(c, log, "subcategory_id"); !ok {
		return model_repo.ListFilter{}, false
	} else {
		f.SubcategoryID = v
	}
	if v, ok := httpx.ParseQueryID(c, log, "brand_id"); !ok {
		return model_repo.ListFilter{}, false
	} else {
		f.BrandID = v
	}
	if v, ok := httpx.ParseQueryID(c, log, "scale_id"); !ok {
		return model_repo.ListFilter{}, false
	} else {
		f.ScaleID = v
	}

	if forceUserID != nil {
		f.UserID = forceUserID
	}

	exact := map[int64]any{}
	ranges := map[int64]model_repo.Range{}

	for key, vals := range c.Request.URL.Query() {
		if !strings.HasPrefix(key, "param_") {
			continue
		}
		rest := strings.TrimPrefix(key, "param_")
		val := ""
		if len(vals) > 0 {
			val = vals[0]
		}

		switch {
		case strings.HasSuffix(rest, "_from"):
			pid, err := strconv.ParseInt(strings.TrimSuffix(rest, "_from"), 10, 64)
			if err != nil || pid <= 0 {
				httpx.RespondError(c, log, apperr.Validation("некорректный параметр "+key,
					map[string]any{key: "invalid_id"}))
				return model_repo.ListFilter{}, false
			}
			num, err := strconv.ParseFloat(val, 64)
			if err != nil {
				httpx.RespondError(c, log, apperr.Validation("некорректный диапазон "+key,
					map[string]any{key: "invalid_number"}))
				return model_repo.ListFilter{}, false
			}
			r := ranges[pid]
			r.From = &num
			ranges[pid] = r

		case strings.HasSuffix(rest, "_to"):
			pid, err := strconv.ParseInt(strings.TrimSuffix(rest, "_to"), 10, 64)
			if err != nil || pid <= 0 {
				httpx.RespondError(c, log, apperr.Validation("некорректный параметр "+key,
					map[string]any{key: "invalid_id"}))
				return model_repo.ListFilter{}, false
			}
			num, err := strconv.ParseFloat(val, 64)
			if err != nil {
				httpx.RespondError(c, log, apperr.Validation("некорректный диапазон "+key,
					map[string]any{key: "invalid_number"}))
				return model_repo.ListFilter{}, false
			}
			r := ranges[pid]
			r.To = &num
			ranges[pid] = r

		default:
			pid, err := strconv.ParseInt(rest, 10, 64)
			if err != nil || pid <= 0 {
				httpx.RespondError(c, log, apperr.Validation("некорректный параметр "+key,
					map[string]any{key: "invalid_id"}))
				return model_repo.ListFilter{}, false
			}
			switch val {
			case "true":
				exact[pid] = true
			case "false":
				exact[pid] = false
			default:
				exact[pid] = val
			}
		}
	}

	if len(exact) > 0 {
		f.ParamsExact = exact
	}
	if len(ranges) > 0 {
		f.ParamsRange = ranges
	}
	return f, true
}
