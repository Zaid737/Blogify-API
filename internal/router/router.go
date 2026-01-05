package router

import (
	"gin3/internal/handlers"
	"gin3/internal/servises"
	"gin3/internal/repository"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	db := database.Connect(cfg)

	repo := repository.NewUserRepository(db)
	service := servises.NewUserService(repo)
	handler := handlers.NewUserHandler(service)


	auth := services.NewAuthService(userService, cfg.JWTSecret)
	authHandler := handlers.NewAuthHandler(auth)


	
	r.POST("/auth/register", authHandler.Register)
	r.POST("/auth/login", authHandler.Login)
	r.POST("/users", handler.CreateUser)
	r.GET("/users", handler.GetUsers)
	r.GET("/users/:id", handler.GetUserByID)
	r.PUT("users/:id", handler.UpdateUser)
	r.DELETE("/users/:id", handler.DeleteUser)
	
	
	protected := r.Group("/")
protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
{
	protected.GET("/profile", userHandler.GetProfile)
}

	return r
}