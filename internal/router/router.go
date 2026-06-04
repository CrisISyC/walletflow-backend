package router

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"walletflow-backend/internal/user"
)

func SetupRouter(db *sql.DB) *gin.Engine {

	r := gin.Default()

	r.GET("/health", health)

	userRepository := user.NewUserRepository(db)
	userService := user.NewUserService(userRepository)
	userHandler := user.NewUserHandler(userService)

	userRoutes := r.Group("/users")
	{
		userRoutes.POST("", userHandler.CreateUser)
	}

	return r
}

func health(ctx *gin.Context) {
	ctx.JSON(200, gin.H{
		"status":  "ok",
		"service": "walletflow",
	})
}
