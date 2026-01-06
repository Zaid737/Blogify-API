package handlers

import (
	"net/http"

	"github.com/Zaid737/Blogify-API/internal/services"
	"github.com/Zaid737/Blogify-API/internal/models"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	auth *services.AuthService
}

func NewAuthHandler(auth *services.AuthService) *AuthHandler {
	return &AuthHandler{auth : auth}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var user struct {
		Name  	 string `json:"name"`
		Email 	 string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	created, err := h.auth.Register(models.User{
		Name:     user.Name,
		Email:    user.Email,
		Password: user.Password,
	})

	if err != nil {
		c.JSON(400, gin.H{"error":err.Error()})
		return
	}

	c.JSON(201, created)
}


func (h *AuthHandler) Login(c *gin.Context) {
	var req struct {
		Email	 string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := h.auth.Login(req.Email, req.Password)
	if err != nil {
		c.JSON(401, gin.H{"error": "invalid credentials"})
		return
	}

	c.JSON(200, gin.H{"token": token})

}