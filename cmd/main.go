// @title           ScaleModelsHub API
// @version         1.0
// @description     API для коллекционирования масштабных моделей техники
// @termsOfService  http://swagger.io/terms/

// @contact.name   ScaleModelsHub
// @contact.url    https://scalemodelshub.example

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /api

// @securityDefinitions.apikey  CookieAuth
// @in                          cookie
// @name                        access_token
// @description                 JWT в HttpOnly cookie

// @securityDefinitions.apikey  CSRFHeader
// @in                          header
// @name                        X-CSRF-Token
// @description                 CSRF-токен (дублирует cookie csrf_token)
package main

import (
	"context"
	"fmt"
	"os"
	"scale_models_hub/internal/app"
	"scale_models_hub/internal/config"
	"scale_models_hub/internal/delivery/router"
	"scale_models_hub/internal/delivery/server"
	"time"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	ctx := context.Background()
	a, err := app.NewApp(ctx, cfg)
	if err != nil {
		return err
	}
	defer a.Close()

	r := router.NewRouter(a)

	srv := server.NewServer(r, server.Config{
		Addr:         ":" + cfg.BackendPort,
		ReadTimeout:  time.Duration(cfg.ReadTimeoutSec) * time.Second,
		WriteTimeout: time.Duration(cfg.WriteTimeoutSec) * time.Second,
		ShutdownTTL:  15 * time.Second,
	}, a.Log)

	return srv.Run()
}
