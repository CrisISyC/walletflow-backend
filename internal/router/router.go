package router

import (
	"database/sql"
	"os"

	"github.com/gin-gonic/gin"

	"walletflow-backend/internal/auth"
	"walletflow-backend/internal/middleware"
	"walletflow-backend/internal/user"
)

func SetupRouter(db *sql.DB) *gin.Engine {

	r := gin.Default()

	r.GET("/health", health)

	// USER MODULE
	userRepository := user.NewUserRepository(db)

	userService := user.NewUserService(
		userRepository,
	)

	userHandler := user.NewUserHandler(
		userService,
	)

	userRoutes := r.Group("/users")
	{
		userRoutes.POST("", userHandler.CreateUser)
		userRoutes.GET("/:id", userHandler.FindById)
	}

	// AUTH MODULE
	authRepository := user.NewUserRepository(db)

	jwtService := auth.NewJWTService(
		os.Getenv("JWT_SECRET"),
	)

	authService := auth.NewAuthService(
		authRepository,
		jwtService,
	)

	authHandler := auth.NewAuthHandler(
		authService,
	)

	authRoutes := r.Group("/auth")
	{
		authRoutes.POST("/login", authHandler.Login)
	}

	//AUTH MODULE
	protected := r.Group("/protected")

	protected.Use(
		middleware.AuthMiddleware(
			os.Getenv("JWT_SECRET"),
		),
	)

	{
		protected.GET("/test", func(c *gin.Context) {

			userID := c.GetInt("user_id")
			email := c.GetString("email")

			c.JSON(200, gin.H{
				"id":   userID,
				"user": email,
			})
		})
	}

	return r
}

func health(ctx *gin.Context) {
	ctx.JSON(200, gin.H{
		"status":  "ok",
		"service": "walletflow",
	})
}
