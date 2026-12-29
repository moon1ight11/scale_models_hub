package config

import (
	"fmt"
	"os"
)

func (c Config) validate() error {
	if c.DBUser == "" || c.DBName == "" {
		return fmt.Errorf("config: DB_USER and DB_NAME are required")
	}
	if len(c.JWTSecret) < 32 {
		return fmt.Errorf("config: JWT_SECRET must be at least 32 chars")
	}
	if c.Env == "production" && len(c.JWTSecret) < 64 {
		return fmt.Errorf("config: JWT_SECRET must be at least 64 chars in production")
	}
	if c.AdminUsername == "" || c.AdminPassword == "" {
		return fmt.Errorf("config: ADMIN_USERNAME and ADMIN_PASSWORD are required")
	}
	switch c.LogLevel {
	case "DEBUG", "INFO", "WARN", "ERROR":
	default:
		return fmt.Errorf("config: LOG_LEVEL must be DEBUG|INFO|WARN|ERROR")
	}
	switch c.Env {
	case "development", "production":
	default:
		return fmt.Errorf("config: ENV must be development|production")
	}
	return nil
}

func (c Config) IsProduction() bool { return c.Env == "production" }

func env(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}
