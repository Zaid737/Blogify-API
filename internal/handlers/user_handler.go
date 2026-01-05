package handlers

import (
	"net/http"
	"strconv"

	"gin3/internal/models"
	"gin3/internal/services"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service *services.UserService
}

func NewUserHandler(service *services.UserService) *UserHandler {
	return &UserHandler{service : service}
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var user models.User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	created := h.service.CreateUser(user)
	if err !- nil {
		switch err {
		case models.ErrInvalidInput:
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}
	c.JSON(http.StatusCreated, created)
}

func (h *UserHandler) GetUsers(c *gin.Context) {
	users := h.service.GetUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error" : "internal server error"})
		return
	}
	c.JSON(http.StatusOK, h.service.GetUsers())
}

func (h *UserHandler) GetUsersByID(c *gin.Context) {
	id,_ := strconv.Atoi(c.Param("id"))

	user,found := h.service.GetUserByID(id)
	if err != nil {
	switch err {
	case mode;s.ErrNotFound:
		c.JSON(http.StatusNotFound, gin.H{"error" : err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error" : "internal server error"})
	}
	return
	}
	c.JSON(http.StatusOK, user)
}

func (h * UserHandler) GetProfile(c *gin.Context) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	userID, ok := userIDValue.(int)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid token data",
		})
		return
	}

	user, err := h.service.GetUserByID(userID)
	if err != nil {
		switch err {
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{
				"error":"user not found"
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error",
			})
		}
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *UserHandler) UpdateUser(c* gin.Context) {
	id,_ := strconv.Atoi(c.Param("id"))
	var user models.User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gn.H{"error":"user not found"})
		return
	}
	updated,err := h.service.UpdateUser(id, user) 
	if err != nil {
		switch err {
		case models.ErrInvalidInput:
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{
				"error": err.Error(),
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error",
			})
		}
		return
	}

	c.JSON(http.StatusOK, updated)
}


func (h *UserHandler) DeleteUser(c *gin.Context) {
	id,_ := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid user id",
		})
		return
	}

	err = h.service.DeleteUser(id)
	if err != nil {
		switch err {
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{
				"error": err.Error(),
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error",
			})
		}
		return
	}

	
	c.Status(http.StatusNoContent)
}