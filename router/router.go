package router

import (
	"goTemplate/internal/client"
	"goTemplate/internal/config"
	"goTemplate/internal/handler"
	"goTemplate/internal/middleware"
	"goTemplate/internal/repository/user"
	"goTemplate/internal/service"

	"github.com/gin-gonic/gin"
)

func Setup(cfg *config.Config) *gin.Engine {
	// Set Gin mode
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	// Global middlewares
	r.Use(middleware.CORS(cfg.AllowedOrigins))

	// Initialize dependencies
	postgrestClient := client.NewPostgREST(cfg.PostgRESTURL)
	userRepo := user.NewUserRepository(postgrestClient)

	// Services
	userService := service.NewUserService(userRepo, cfg.JWTSecret)

	// Handlers
	userHandler := handler.NewUserHandler(userService)

	// API routes
	api := r.Group("/api")
	{
		// User routes
		users := api.Group("/users")
		{
			// Public routes (no authentication required)
			users.POST("/login", userHandler.Login)
			users.POST("/register", userHandler.Register)

			// Protected routes (authentication required)
			protected := users.Group("")
			protected.Use(middleware.Auth(cfg.JWTSecret))
			{
				protected.GET("/me", userHandler.GetMe)
				protected.GET("", userHandler.GetUsers)
				protected.GET("/:id", userHandler.GetUser)
				protected.PUT("/:id", userHandler.UpdateUser)
				protected.PUT("/:id/password", userHandler.ChangePassword)
				protected.DELETE("/:id", userHandler.DeleteUser)
			}
		}
	}

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"env":    cfg.Env,
		})
	})

	return r
}
