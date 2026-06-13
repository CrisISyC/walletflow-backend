package user

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service *UserService
}

func NewUserHandler(service *UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) CreateUser(c *gin.Context) {

	var req CreateUserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	user := User{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	}

	createdUser, err := h.service.CreateUser(user)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp := UserResponse{
		ID:        createdUser.ID,
		Name:      createdUser.Name,
		Email:     createdUser.Email,
		CreatedAt: createdUser.CreatedAt.Format("2006-01-02 15:04:05"),
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *UserHandler) FindById(c *gin.Context) {
	idStr := c.Param("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Invalid ID format",
			"detail": "ID must be a positive integer",
		})
		return
	}

	if id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Invalid ID value",
			"detail": "ID must be greater than zero",
		})
		return
	}

	if id > 2147483647 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Invalid ID value",
			"detail": "ID exceeds maximum allowed value",
		})
		return
	}

	findUser, err := h.service.FindUserById(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "User not found",
			})
			log.Printf("Error fetching user %d: %v", id, err)
			return
		}

		log.Printf("Error fetching user %d: %v", id, err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Internal server error",
		})
		return
	}

	resp := UserResponse{
		ID:        findUser.ID,
		Name:      findUser.Name,
		Email:     findUser.Email,
		CreatedAt: findUser.CreatedAt.Format("2006-01-02 15:04:05"),
	}

	c.JSON(http.StatusOK, resp)
}
