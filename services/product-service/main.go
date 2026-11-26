package main

import (
	"log"
	"net/http"

	"github.com/AfshinNajafi74/gocommerce/services/product-service/config"
	"github.com/AfshinNajafi74/gocommerce/services/product-service/handlers"
	"github.com/AfshinNajafi74/gocommerce/services/product-service/models"
	"github.com/AfshinNajafi74/gocommerce/services/product-service/repositories"
	"github.com/gin-gonic/gin"
)

func main() {

	// 1. Connect to PostgreSQL
	db, err := config.ConnectDatabase()

	if err != nil {
		log.Fatal(err)
	}

	log.Println("Database connected successfully")

	// 2. Auto Migration
	if err := db.AutoMigrate(&models.Product{}); err != nil {
		log.Fatal("Migration failed:", err)
	}

	log.Println("Database migration completed")

	// 3. Initialize Repository
	productRepository := repositories.NewProductRepository(db)

	// 4. Initialize Handler
	productHandler := handlers.NewProductHandler(productRepository)

	// 5. Initialize Router
	router := gin.Default()

	// Health Check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "product-service",
		})
	})

	// Product Routes
	api := router.Group("/api/v1")
	{
		api.GET("/products", productHandler.GetProducts)
		api.GET("/products/:id", productHandler.GetProductByID)
		api.POST("/products", productHandler.CreateProduct)
	}

	log.Println("Product Service running on :8081")

	if err := router.Run(":8081"); err != nil {
		log.Fatal(err)
	}
}
