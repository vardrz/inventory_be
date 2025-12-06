package main

import (
	"inventory_be/config"
	"inventory_be/controllers"
	"inventory_be/models"
	"inventory_be/repository"
	"inventory_be/routes"
	"inventory_be/services"
	"log"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Connect to database
	config.ConnectDatabase()

	// Auto migrate database schema
	err := config.DB.AutoMigrate(
		&models.User{},
		&models.Gudang{},
		&models.Supplier{},
		&models.Jenis{},
		&models.Satuan{},
		&models.Product{},
		&models.Transaction{},
	)
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// Drop unique index on product code if exists (to allow soft deletes with same code)
	if config.DB.Migrator().HasIndex(&models.Product{}, "idx_product_m_code") {
		config.DB.Migrator().DropIndex(&models.Product{}, "idx_product_m_code")
	}

	log.Println("Database migration completed successfully")

	// Initialize repositories
	userRepo := repository.NewUserRepository(config.DB)
	gudangRepo := repository.NewGudangRepository(config.DB)
	supplierRepo := repository.NewSupplierRepository(config.DB)
	jenisRepo := repository.NewJenisRepository(config.DB)
	satuanRepo := repository.NewSatuanRepository(config.DB)
	productRepo := repository.NewProductRepository(config.DB)
	transactionRepo := repository.NewTransactionRepository(config.DB)

	// Initialize services
	authService := services.NewAuthService(userRepo)
	transactionService := services.NewTransactionService(transactionRepo, productRepo)

	// Initialize controllers
	authCtrl := controllers.NewAuthController(authService)
	gudangCtrl := controllers.NewGudangController(gudangRepo)
	supplierCtrl := controllers.NewSupplierController(supplierRepo)
	jenisCtrl := controllers.NewJenisController(jenisRepo)
	satuanCtrl := controllers.NewSatuanController(satuanRepo)
	productCtrl := controllers.NewProductController(productRepo)
	transactionCtrl := controllers.NewTransactionController(transactionService)

	// Setup Gin router
	r := gin.Default()

	// Allow all origins for CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           365 * 24 * time.Hour,
	}))

	// Static file serving
	r.Static("/public", "./public")

	// Setup routes
	routes.SetupRoutes(
		r,
		authCtrl,
		gudangCtrl,
		supplierCtrl,
		jenisCtrl,
		satuanCtrl,
		productCtrl,
		transactionCtrl,
	)

	// Get port from environment
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	// Start server
	log.Printf("Server starting on port %s...\n", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
