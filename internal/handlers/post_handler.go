package handlers

import (
	"net/http"
	"strconv"

	"github.com/Zaid737/Blogify-API/internal/models"
	"github.com/Zaid737/Blogify-API/internal/services"

	"github.com/gin-gonic/gin"
)

type PostHandler struct {
	service *services.PostService
}

func NewPostHandler(service *services.PostService) *PostHandler {
	return &PostHandler{service : service}
}


func (h *PostHandler) CreatePost(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var post models.Post
	if err := c.ShouldBindJSON(&post); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	post.AuthorID = userID.(int)

	created, err := h.service.CreatePost(post)
	if err != nil {
		switch err {
		case models.ErrInvalidInput:
			c.JSON(http.StatusBadRequest, gin.H{"error":err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error":"internal server error"})
		}
		return
	}

	c.JSON(http.StatusCreated, created)
}

func (h *PostHandler) GetPosts(c *gin.Context) {
	posts, err := h.service.GetPosts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error" : "internal server error"})
		return
	}
	c.JSON(http.StatusOK, posts)
}


func (h *PostHandler) GetPostByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":"Invalid post id"})
		return
	}

	post, err := h.service.GetPostByID(id)
	if err != nil {
		switch err {
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error" : "post not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error" : "Internal server error"})
		}
		return
	}
	c.JSON(http.StatusOK, post)
}