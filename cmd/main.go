package main

import (
	"EmailSender/internal/configs"
	"EmailSender/internal/controllers"
	"EmailSender/internal/data/models"
	"EmailSender/internal/data/repositories"
	"EmailSender/internal/infrastructure/rabbitmq"
	"EmailSender/internal/services"
	"EmailSender/internal/workers"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using defaults.")
	}

	db, err := configs.ConnectDD()
	if err != nil {
		log.Fatal("Failed to connect to database")
	}

	err = db.AutoMigrate(&models.Email{})
	if err != nil {
		return
	}

	rabbitClient, err := rabbitmq.Connect()
	if err != nil {
		log.Fatal("Failed to connect to rabbitmq", err)
	}
	defer rabbitClient.Close()

	emailRepo := repositories.NewEmailRepository(db)
	emailService := services.NewEmailService(emailRepo, rabbitClient)
	emailController := controllers.NewEmailController(emailService)

	workers.StartEmailConsumer(rabbitClient, emailRepo)

	router := gin.Default()
	controllers.RegisterRoutes(router, emailController)
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}
	log.Println("Server starting on port " + port)
	err = router.Run(":" + port)
	if err != nil {
		log.Fatal("Failed to start server", err)
	}
}
