package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/juanosma5-dotcom/go-tasks-api/config"
	"github.com/juanosma5-dotcom/go-tasks-api/models"
	"github.com/juanosma5-dotcom/go-tasks-api/routes"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("❌ Error loading .env file")
	}

	config.ConnectDB()
	config.DB.AutoMigrate(&models.Task{})

	router := gin.Default()
	routes.SetupRoutes(router)

	port := os.Getenv("PORT")
	router.Run(":" + port)
}
