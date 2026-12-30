package config

import (
	"fmt"
	"strconv"
	"strings"
)

func Load() (Config, error) {
	c := Config{
		DBHost:         env("DB_HOST", "postgres"),
		DBPort:         env("DB_PORT", "5432"),
		DBUser:         env("DB_USER", ""),
		DBPassword:     env("DB_PASSWORD", ""),
		DBName:         env("DB_NAME", ""),
		JWTSecret:      env("JWT_SECRET", ""),
		AdminUsername:  env("ADMIN_USERNAME", ""),
		AdminPassword:  env("ADMIN_PASSWORD", ""),
		Env:            env("ENV", "development"),
		LogLevel:       strings.ToUpper(env("LOG_LEVEL", "INFO")),
		LogFile:        env("LOG_FILE", "/app/logs/app.log"),
		FrontendOrigin: env("FRONTEND_ORIGIN", "http://localhost:5173"),
		BackendPort:    env("BACKEND_PORT", "8080"),
		UploadDir:      env("UPLOAD_DIR", "/app/uploads"),
		MigrationsDir:  env("MIGRATIONS_DIR", "/app/migrations"),
	}

	maxMB, err := strconv.ParseInt(env("MAX_UPLOAD_SIZE_MB", "5"), 10, 64)
	if err != nil || maxMB <= 0 {
		return Config{}, fmt.Errorf("config: MAX_UPLOAD_SIZE_MB must be positive int")
	}
	c.MaxUploadSizeBytes = maxMB * 1024 * 1024

	maxImg, err := strconv.Atoi(env("MAX_IMAGES_PER_MODEL", "5"))
	if err != nil || maxImg <= 0 {
		return Config{}, fmt.Errorf("config: MAX_IMAGES_PER_MODEL must be positive int")
	}
	c.MaxImagesPerModel = maxImg

	readSec, err := strconv.Atoi(env("READ_TIMEOUT_SEC", "15"))
	if err != nil || readSec <= 0 {
		return Config{}, fmt.Errorf("config: READ_TIMEOUT_SEC must be positive int")
	}
	c.ReadTimeoutSec = readSec

	writeSec, err := strconv.Atoi(env("WRITE_TIMEOUT_SEC", "60"))
	if err != nil || writeSec <= 0 {
		return Config{}, fmt.Errorf("config: WRITE_TIMEOUT_SEC must be positive int")
	}
	c.WriteTimeoutSec = writeSec

	if err := c.validate(); err != nil {
		return Config{}, err
	}
	return c, nil
}
