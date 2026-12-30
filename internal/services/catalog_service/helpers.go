package catalog_service

import (
	"scale_models_hub/internal/apperr"
	"strconv"
	"strings"
)

func parseRatio(value string) int {
	parts := strings.SplitN(value, ":", 2)
	if len(parts) != 2 {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil || n <= 0 {
		return 0
	}
	return n
}

func normalizeColor(c string) (string, error) {
	c = strings.TrimSpace(c)
	if c == "" {
		return "#64748b", nil
	}
	if !colorRe.MatchString(c) {
		return "", apperr.Validation("color: ожидается hex #RRGGBB",
			map[string]any{"color": "invalid"})
	}
	return strings.ToLower(c), nil
}
