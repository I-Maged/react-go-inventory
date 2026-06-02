package main

import (
	"log"

	"backend/config"
	"backend/controllers"
	"backend/jobs"
	"backend/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	log.Println("Starting Real-Time Inventory Server...")

	// Connect to database
	config.ConnectDB()

	// Start background jobs
	jobs.StartStockChecker()

	r := gin.Default()

	// Setup CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	api := r.Group("/api")
	{
		api.POST("/login", controllers.Login)

		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware())
		{
			protected.GET("/items", controllers.GetItems)
			protected.GET("/categories", controllers.GetCategories)
			
			// Manager only routes
			manager := protected.Group("/")
			manager.Use(middleware.ManagerOnly())
			{
				manager.PUT("/items/:id", controllers.UpdateItem)
			}
		}
	}

	log.Println("Server listening on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
