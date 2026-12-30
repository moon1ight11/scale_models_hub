package router

import (
	"github.com/gin-gonic/gin"

	_ "scale_models_hub/docs"
	"scale_models_hub/internal/app"
	"scale_models_hub/internal/delivery/middleware"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func NewRouter(a *app.App) *gin.Engine {
	if a.Cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()

	if !a.Cfg.IsProduction() {
		r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	r.Use(middleware.RequestID())
	r.Use(middleware.Logger(a.Log))
	r.Use(middleware.Recoverer(a.Log))
	r.Use(middleware.CORS(a.Cfg.FrontendOrigin))

	r.Static("/uploads", a.Cfg.UploadDir)

	r.GET("/health", a.Health.Health)

	api := r.Group("/api")
	api.Use(a.GlobalLimiter.Middleware(middleware.KeyByIP))
	api.Use(middleware.Auth(a.AuthService))

	authGroup := api.Group("/auth")
	{
		authGroup.POST("/register",
			a.RegisterLimiter.Middleware(middleware.KeyByIP),
			a.Auth.Register,
		)
		authGroup.POST("/login",
			a.LoginLimiter.Middleware(middleware.KeyByIP),
			a.Auth.Login,
		)
		authGroup.POST("/logout",
			middleware.RequireAuth(),
			middleware.CSRF(),
			a.Auth.Logout,
		)
		authGroup.GET("/me",
			middleware.RequireAuth(),
			a.Auth.Me,
		)
	}

	protected := api.Group("")
	protected.Use(middleware.RequireAuth())
	protected.Use(middleware.CSRF())
	{
		protected.GET("/categories", a.Catalog.ListCategories)
		protected.GET("/categories/:id/subcategories", a.Catalog.ListSubcategories)
		protected.GET("/subcategories/:id/parameters", a.Catalog.ListParameters)
		protected.GET("/manufacturers", a.Catalog.ListManufacturers)
		protected.GET("/marques", a.Catalog.ListMarques)
		protected.GET("/scales", a.Catalog.ListScales)

		protected.GET("/models", a.Models.List)
		protected.GET("/models/:id", a.Models.GetByID)
		protected.POST("/models",
			a.ModelCreateLimiter.Middleware(middleware.KeyByUser),
			a.Models.Create,
		)
		protected.PUT("/models/:id", a.Models.Update)
		protected.DELETE("/models/:id", a.Models.Delete)
		protected.POST("/models/:id/images",
			a.ImageUploadLimiter.Middleware(middleware.KeyByUser),
			a.Models.UploadImages,
		)
		protected.DELETE("/models/:id/images/:image_id", a.Models.DeleteImage)

		protected.GET("/users/me", a.Users.Me)
		protected.PUT("/users/me", a.Users.UpdateMe)
		protected.PUT("/users/me/password", a.Users.ChangePassword)
		protected.GET("/users/me/stats", a.Users.Stats)
		protected.GET("/users/me/models", a.Users.MyModels)

		adminGroup := protected.Group("/admin")
		adminGroup.Use(middleware.RequireAdmin())
		{
			adminGroup.GET("/stats", a.Admin.Stats)

			adminGroup.POST("/categories", a.Admin.CreateCategory)
			adminGroup.PUT("/categories/:id", a.Admin.UpdateCategory)
			adminGroup.DELETE("/categories/:id", a.Admin.DeleteCategory)

			adminGroup.POST("/subcategories", a.Admin.CreateSubcategory)
			adminGroup.PUT("/subcategories/:id", a.Admin.UpdateSubcategory)
			adminGroup.DELETE("/subcategories/:id", a.Admin.DeleteSubcategory)

			adminGroup.POST("/parameters", a.Admin.CreateParameter)
			adminGroup.PUT("/parameters/:id", a.Admin.UpdateParameter)
			adminGroup.DELETE("/parameters/:id", a.Admin.DeleteParameter)

			adminGroup.POST("/manufacturers", a.Admin.CreateManufacturer)
			adminGroup.PUT("/manufacturers/:id", a.Admin.UpdateManufacturer)
			adminGroup.DELETE("/manufacturers/:id", a.Admin.DeleteManufacturer)

			adminGroup.POST("/marques", a.Admin.CreateMarque)
			adminGroup.PUT("/marques/:id", a.Admin.UpdateMarque)
			adminGroup.DELETE("/marques/:id", a.Admin.DeleteMarque)

			adminGroup.POST("/scales", a.Admin.CreateScale)
			adminGroup.PUT("/scales/:id", a.Admin.UpdateScale)
			adminGroup.DELETE("/scales/:id", a.Admin.DeleteScale)
		}
	}

	return r
}
