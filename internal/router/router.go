package router

import (
	"github.com/Zaid737/Blogify-API/internal/config"
	"github.com/Zaid737/Blogify-API/internal/database"
	"github.com/Zaid737/Blogify-API/internal/handlers"
	"github.com/Zaid737/Blogify-API/internal/middleware"
	"github.com/Zaid737/Blogify-API/internal/repository"
	"github.com/Zaid737/Blogify-API/internal/services"

	"github.com/gin-gonic/gin"
)

func SetupRouter(cfg *config.Config) *gin.Engine {
	r := gin.Default()

	// Database
	db := database.Connect(cfg)

	// User domain
	userRepo := repository.NewUserRepository(db)
	userService := services.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService)

	// Auth
	authService := services.NewAuthService(userService, cfg.JWTSecret)
	authHandler := handlers.NewAuthHandler(authService)

	// Posts domain
	postRepo := repository.NewPostRepository(db)
	postService := services.NewPostService(postRepo)
	postHandler := handlers.NewPostHandler(postService)

	// Auth routes
	r.POST("/auth/register", authHandler.Register)
	r.POST("/auth/login", authHandler.Login)

	// User routes
	r.POST("/users", userHandler.CreateUser)
	r.GET("/users", userHandler.GetUsers)
	r.GET("/users/:id", userHandler.GetUserByID)
	r.PUT("/users/:id", userHandler.UpdateUser)
	r.DELETE("/users/:id", userHandler.DeleteUser)

	// Public post routes
	r.GET("/posts", postHandler.GetPosts)
	r.GET("/posts/:id", postHandler.GetPostByID)

	// Protected routes
	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		protected.GET("/profile", userHandler.GetProfile)
		protected.POST("/posts", postHandler.CreatePost)
	}

	return r
}
