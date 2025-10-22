package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/yourusername/go-gin-api/database"
	"github.com/yourusername/go-gin-api/handlers"
	"github.com/yourusername/go-gin-api/middleware"
	"github.com/yourusername/go-gin-api/services"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET not set in .env")
	}

	database.Connect()
	database.AutoMigrateDatabase(database.DB)

	r := gin.Default()

	authService := services.NewAuthService()
	authHandler := handlers.NewAuthHandler(authService)

	r.POST("/register", authHandler.Register)
	r.POST("/login", authHandler.Login)

	api := r.Group("/api", middleware.AuthMiddleware())
	{
		api.GET("/protected", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "You are authorized ✅"})
		})
	}

	r.Run(":8080")
}
