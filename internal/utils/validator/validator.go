package validator

import (
	"regexp"
	"scale_models_hub/internal/apperr"
	"strings"
)

var slugRe = regexp.MustCompile(`^[a-z0-9-]{2,100}$`)

func Username(u string) error {
	if len(u) < 3 || len(u) > 50 {
		return apperr.Validation("username должен быть от 3 до 50 символов",
			map[string]any{"username": "length"})
	}
	for _, r := range u {
		ok := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '_'
		if !ok {
			return apperr.Validation("username: только латиница, цифры и _",
				map[string]any{"username": "charset"})
		}
	}
	return nil
}

func Password(p string) error {
	if len(p) < 8 {
		return apperr.Validation("пароль должен быть минимум 8 символов",
			map[string]any{"password": "min_length"})
	}
	var hasLetter, hasDigit bool
	for _, r := range p {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z':
			hasLetter = true
		case r >= '0' && r <= '9':
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return apperr.Validation("пароль должен содержать букву и цифру",
			map[string]any{"password": "complexity"})
	}
	return nil
}

func Phone(p string) error {
	if len(p) < 5 || len(p) > 20 {
		return apperr.Validation("phone: от 5 до 20 символов",
			map[string]any{"phone": "length"})
	}
	for _, r := range p {
		ok := (r >= '0' && r <= '9') || r == '+' || r == '-' ||
			r == '(' || r == ')' || r == ' '
		if !ok {
			return apperr.Validation("phone: недопустимые символы",
				map[string]any{"phone": "charset"})
		}
	}
	return nil
}

func City(c string) error {
	if len(c) < 1 || len(c) > 100 {
		return apperr.Validation("city: от 1 до 100 символов",
			map[string]any{"city": "length"})
	}
	return nil
}

func Name(n string) error {
	t := strings.TrimSpace(n)
	if len(t) < 1 || len(t) > 100 {
		return apperr.Validation("name: от 1 до 100 символов",
			map[string]any{"name": "length"})
	}
	return nil
}

func Slug(s string) error {
	if !slugRe.MatchString(strings.TrimSpace(s)) {
		return apperr.Validation("slug: только [a-z0-9-], 2–100 символов",
			map[string]any{"slug": "format"})
	}
	return nil
}

func ModelName(n string) error {
	t := strings.TrimSpace(n)
	if len(t) < 1 || len(t) > 200 {
		return apperr.Validation("название модели: от 1 до 200 символов",
			map[string]any{"name": "length"})
	}
	return nil
}

func Description(d string) error {
	if len(d) > 5000 {
		return apperr.Validation("описание: максимум 5000 символов",
			map[string]any{"description": "length"})
	}
	return nil
}

// NormalizeOptional: "" → nil, иначе указатель на обрезанную строку.
func NormalizeOptional(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}
	return &t
}
