package router

import (
	"github.com/gin-gonic/gin"
	"github.com/maurovilarino/tvselector/backend/config"
	"github.com/maurovilarino/tvselector/backend/handlers"
	"github.com/maurovilarino/tvselector/backend/middleware"
	"github.com/maurovilarino/tvselector/backend/repositories"
	"github.com/maurovilarino/tvselector/backend/services"
	"gorm.io/gorm"
)

// SetupRouter creates and configures the Gin engine with all application routes.
//
// Public routes (no authentication required):
//   - POST /register — create a new user account
//   - POST /login    — authenticate and receive a JWT
//
// Protected routes (require a valid JWT via AuthMiddleware):
//   - GET    /search       — proxy search to the OMDb/IMDb API
//   - GET    /media        — list the authenticated user's MediaItems
//   - POST   /media        — add a new MediaItem to the user's list
//   - PATCH  /media/:id    — update status or rating of a MediaItem
//   - DELETE /media/:id    — remove a MediaItem from the user's list
func SetupRouter(cfg *config.Config, db *gorm.DB) *gin.Engine {
	engine := gin.New()
	engine.Use(gin.Recovery())
	engine.Use(gin.Logger())

	// Instantiate repositories and services via dependency injection.
	userRepo := repositories.NewUserRepository(db)
	mediaRepo := repositories.NewMediaRepository(db)
	omdbProxy := services.NewOMDbProxyService(cfg.OMDbAPIKey)

	// Public group — no authentication middleware.
	public := engine.Group("/")
	{
		public.POST("/register", handlers.RegisterHandler(userRepo))
		public.POST("/login", handlers.LoginHandler(userRepo, cfg.JWTSecret))
	}

	// Protected group — all routes require a valid JWT.
	protected := engine.Group("/")
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		protected.GET("/search", handlers.SearchHandler(omdbProxy))
		protected.GET("/media", handlers.ListMediaHandler(mediaRepo))
		protected.POST("/media", handlers.CreateMediaHandler(mediaRepo))
		protected.PATCH("/media/:id", handlers.PatchMediaHandler(mediaRepo))
		protected.DELETE("/media/:id", handlers.DeleteMediaHandler(mediaRepo))
	}

	return engine
}
