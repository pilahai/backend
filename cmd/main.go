package main

import (
	"log"
	"pilahai/config"
	"pilahai/models"
	"pilahai/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()

	// Auto Migrate
	if err := config.DB.AutoMigrate(&models.Classification{}); err != nil {
		log.Fatal("Migration failed:", err)
	}

	r := gin.Default()

	// Routes
	routes.SetupRoutes(r)

	r.Run(":8080")
}
