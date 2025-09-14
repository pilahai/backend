package routes

import (
	"pilahai/controllers"
	"pilahai/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// Pakai middleware logger custom
	r.Use(middlewares.LoggerMiddleware())

	// Example route
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	r.POST("/classify", controllers.Classify)
	r.GET("/classifications", controllers.GetAll)
	r.GET("/classifications/:id", controllers.GetByID)
	r.PUT("/classifications/:id/feedback", controllers.Feedback)
}
