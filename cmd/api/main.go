package main

import (
	"fmt"
	"log"
	"os"

	"walletflow-backend/internal/database"
	"walletflow-backend/internal/router"

	"github.com/joho/godotenv"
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

	PORT := os.Getenv("PORT")

	fmt.Println("Port:", PORT)

	// Crear servidor con rutas
	r := router.SetupRouter(db)

	err = r.Run(":" + PORT)

	if err != nil {
		log.Fatal("Error starting server:", err)
	}
}
