package app

import (
	"context"
	"fmt"
	"scale_models_hub/internal/config"

	"scale_models_hub/internal/delivery/handlers/admin_handlers"
	"scale_models_hub/internal/delivery/handlers/auth_handlers"
	"scale_models_hub/internal/delivery/handlers/catalog_handlers"
	"scale_models_hub/internal/delivery/handlers/health_handlers"
	"scale_models_hub/internal/delivery/handlers/models_handlers"
	"scale_models_hub/internal/delivery/handlers/users_handlers"
	"scale_models_hub/internal/delivery/middleware"
	"scale_models_hub/internal/repos/category_repo"
	"scale_models_hub/internal/repos/db"
	"scale_models_hub/internal/repos/manufacturer_repo"
	"scale_models_hub/internal/repos/marque_repo"
	"scale_models_hub/internal/repos/model_image_repo"
	"scale_models_hub/internal/repos/model_repo"
	"scale_models_hub/internal/repos/parameter_repo"
	"scale_models_hub/internal/repos/scale_repo"
	"scale_models_hub/internal/repos/subcategory_repo"
	"scale_models_hub/internal/repos/user_repo"
	"scale_models_hub/internal/services/auth_service"
	"scale_models_hub/internal/services/catalog_service"
	"scale_models_hub/internal/services/model_service"
	"scale_models_hub/internal/services/parameter_service"
	"scale_models_hub/internal/services/upload_service"
	"scale_models_hub/internal/services/user_service"
	"scale_models_hub/pkg/logger"

	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	Cfg  config.Config
	Log  *logger.Logger
	Pool *pgxpool.Pool

	Auth    *auth_handlers.AuthHandler
	Catalog *catalog_handlers.CatalogHandler
	Admin   *admin_handlers.AdminHandler
	Models  *models_handlers.ModelsHandler
	Users   *users_handlers.UserHandler
	Health  *health_handlers.HealthHandler

	AuthService        *auth_service.AuthService
	GlobalLimiter      *middleware.RateLimiter
	LoginLimiter       *middleware.RateLimiter
	RegisterLimiter    *middleware.RateLimiter
	ModelCreateLimiter *middleware.RateLimiter
	ImageUploadLimiter *middleware.RateLimiter
}

func NewApp(ctx context.Context, cfg config.Config) (*App, error) {
	log, err := logger.New(cfg.LogLevel, cfg.LogFile)
	if err != nil {
		return nil, fmt.Errorf("logger: %w", err)
	}

	log.Info("starting ScaleModelsHub",
		"component", "main",
		"env", cfg.Env,
		"log_level", cfg.LogLevel,
	)

	pool, err := db.NewPool(ctx, db.PoolConfig{
		Host:     cfg.DBHost,
		Port:     cfg.DBPort,
		User:     cfg.DBUser,
		Password: cfg.DBPassword,
		DBName:   cfg.DBName,
		MaxConns: 20,
	})
	if err != nil {
		log.Close()
		return nil, fmt.Errorf("db pool: %w", err)
	}
	log.Info("db connected", "component", "db", "host", cfg.DBHost, "db", cfg.DBName)

	dsn := db.DSN(db.PoolConfig{
		Host: cfg.DBHost, Port: cfg.DBPort,
		User: cfg.DBUser, Password: cfg.DBPassword, DBName: cfg.DBName,
	})
	if err := db.Migrate(dsn, cfg.MigrationsDir); err != nil {
		pool.Close()
		log.Close()
		return nil, fmt.Errorf("migrations: %w", err)
	}
	log.Info("migrations applied", "component", "db")

	if err := db.EnsureAdmin(ctx, pool, cfg.AdminUsername, cfg.AdminPassword); err != nil {
		pool.Close()
		log.Close()
		return nil, fmt.Errorf("ensure admin: %w", err)
	}
	log.Info("admin ensured", "component", "db", "username", cfg.AdminUsername)

	usersRepo := user_repo.NewUserRepository(pool)
	categoriesRepo := category_repo.NewCategoryRepository(pool)
	subcategoriesRepo := subcategory_repo.NewSubcatRepository(pool)
	parametersRepo := parameter_repo.NewParametersRepository(pool)
	manufacturersRepo := manufacturer_repo.NewManufacturerRepository(pool)
	marquesRepo := marque_repo.NewMarqueRepository(pool)
	scalesRepo := scale_repo.NewScaleRepository(pool)
	modelsRepo := model_repo.NewModelRepository(pool)
	imagesRepo := model_image_repo.NewModelImageRepository(pool)

	authSvc := auth_service.NewAuthService(usersRepo, cfg.JWTSecret)
	userSvc := user_service.NewUserService(usersRepo)
	catalogSvc := catalog_service.NewCatalogService(
		categoriesRepo,
		subcategoriesRepo,
		parametersRepo,
		manufacturersRepo,
		marquesRepo,
		scalesRepo,
	)
	parameterSvc := parameter_service.NewParameterService(
		pool,
		parametersRepo,
		modelsRepo,
	)
	modelSvc := model_service.NewModelService(
		pool,
		modelsRepo,
		imagesRepo,
		parametersRepo,
		subcategoriesRepo,
		manufacturersRepo,
		marquesRepo,
		model_service.Config{
			UploadDir: cfg.UploadDir,
			MaxImages: cfg.MaxImagesPerModel,
		},
	)
	uploadSvc := upload_service.NewUploadService(
		pool,
		imagesRepo,
		modelsRepo,
		upload_service.Config{
			UploadDir:          cfg.UploadDir,
			MaxImagesPerModel:  cfg.MaxImagesPerModel,
			MaxUploadSizeBytes: cfg.MaxUploadSizeBytes,
		},
	)

	a := &App{
		Cfg:  cfg,
		Log:  log,
		Pool: pool,

		Auth:    auth_handlers.NewAuthHandler(log, authSvc, userSvc, cfg.IsProduction()),
		Catalog: catalog_handlers.NewCatalogHandler(log, catalogSvc),
		Admin:   admin_handlers.NewAdminHandler(log, catalogSvc, parameterSvc, userSvc),
		Models: models_handlers.NewModelsHandler(
			log,
			modelSvc,
			uploadSvc,
			cfg.MaxUploadSizeBytes,
			cfg.MaxImagesPerModel,
		),
		Users:  users_handlers.NewUserHandler(log, userSvc, modelSvc),
		Health: health_handlers.NewHealthHandler(pool),

		AuthService:        authSvc,
		GlobalLimiter:      middleware.NewRateLimiter(200),
		LoginLimiter:       middleware.NewRateLimiter(5),
		RegisterLimiter:    middleware.NewRateLimiter(3),
		ModelCreateLimiter: middleware.NewRateLimiter(20),
		ImageUploadLimiter: middleware.NewRateLimiter(10),
	}
	return a, nil
}

func (a *App) Close() {
	if a.Pool != nil {
		a.Pool.Close()
	}
	if a.Log != nil {
		a.Log.Close()
	}
}
