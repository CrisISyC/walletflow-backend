package main

import (
	"fmt"
	"log"
	"os"

	"walletflow-backend/internal/database"

	"github.com/joho/godotenv"

	"github.com/gin-gonic/gin"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Println("Could not load .env")
	}

	// Conectar DB
	db, err := database.ConnectDB()

	if err != nil {
		log.Fatal("Error connecting database:", err)
	}

	defer db.Close()

	// Crear servidor
	PORT := os.Getenv("PORT")

	fmt.Print("Port: ", PORT)
	router := gin.Default()

	router.GET("/health", health)

	router.Run(":" + PORT)
}

func health(ctx *gin.Context) {

	ctx.String(200, "Service Up")
}
