package main

import (
	"log"
	"net/http"
	"os"

	"driver-service/internal/handler"
	"driver-service/internal/repository"
	"driver-service/internal/service"
	"shared/database"

	"github.com/gin-gonic/gin"
)

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func main() {
	// Ayarları environment variable'lardan okuyoruz
	port := getEnv("DRIVER_SERVICE_PORT", ":8081")
	mongoURI := getEnv("MONGO_URI", "mongodb://localhost:27017")
	dbName := getEnv("DB_NAME", "go_proj")
	env := getEnv("ENV", "development")

	// MongoDB'ye bağlanıyoruz
	mongoService, err := database.NewMongoService(mongoURI, dbName)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer mongoService.Disconnect()

	// Katmanları başlatıyoruz (repository -> service -> handler)
	driverRepo := repository.NewDriverRepository(mongoService.GetCollection("drivers"))
	driverService := service.NewDriverService(driverRepo)
	driverHandler := handler.NewDriverHandler(driverService)

	// Production'daysa Gin'i release mode'a alıyoruz
	if env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Gin router'ı oluşturuyoruz
	r := gin.Default()

	// Health check endpoint - servisin durumunu kontrol için
	r.GET("/health", func(c *gin.Context) {
		dbStatus := "connected"
		if err := mongoService.HealthCheck(); err != nil {
			dbStatus = "disconnected"
		}
		c.JSON(http.StatusOK, gin.H{
			"status":   "ok",
			"service":  "driver-service",
			"database": dbStatus,
		})
	})

	// Sürücü endpoint'leri
	drivers := r.Group("/api/v1/drivers")
	{
		drivers.POST("", driverHandler.Create)
		drivers.GET("", driverHandler.GetAll)
		drivers.POST("/nearby", driverHandler.GetNearby)
		drivers.GET("/:id", driverHandler.GetByID)
		drivers.PUT("/:id", driverHandler.Update)
		drivers.PATCH("/:id/location", driverHandler.UpdateLocation)
		drivers.DELETE("/:id", driverHandler.Delete)
	}

	log.Printf("Driver Service starting on %s", port)
	if err := r.Run(port); err != nil {
		log.Fatalf("Failed to start Driver Service: %v", err)
	}
}
