package main

import (
	"fmt"
	"log"
	"os"
	"warehouse-management/internal/api/handlers"
	"warehouse-management/internal/domain"
	"warehouse-management/internal/repository"
	"warehouse-management/internal/service"

	"github.com/joho/godotenv"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	_ "warehouse-management/docs" // Import generated docs
)

// @title Warehouse Management System API
// @version 1.0
// @description A professional WMS using Gin and GORM with Layered N-Tier Architecture
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@warehouse.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /api/v1
func main() {
	// Load .env file (if present) so environment variables are available in dev
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found or failed to load — continuing with environment variables")
	}
	// Database connection configuration
	defaultDSN := "host=localhost user=postgres password=postgres dbname=warehouse_db port=5432 sslmode=disable TimeZone=UTC"
	dsn := getEnv("DATABASE_URL", defaultDSN)

	// Initialize database connection
	db, err := initDatabase(dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Run migrations
	if err := runMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize repositories
	productRepo := repository.NewProductRepository(db)
	warehouseRepo := repository.NewWarehouseRepository(db)
	stockItemRepo := repository.NewStockItemRepository(db)
	stockMovementRepo := repository.NewStockMovementRepository(db)

	// Initialize services
	productService := service.NewProductService(productRepo)
	warehouseService := service.NewWarehouseService(warehouseRepo)
	inventoryService := service.NewInventoryService(db, stockItemRepo, stockMovementRepo, warehouseRepo)
	movementService := service.NewStockMovementService(stockMovementRepo)

	// Initialize handlers
	productHandler := handlers.NewProductHandler(productService)
	warehouseHandler := handlers.NewWarehouseHandler(warehouseService)
	inventoryHandler := handlers.NewInventoryHandler(inventoryService)
	movementHandler := handlers.NewStockMovementHandler(movementService)

	// Setup router
	router := setupRouter(productHandler, warehouseHandler, inventoryHandler, movementHandler)

	// Start server
	port := getEnv("PORT", "8080")
	log.Printf("Starting server on port %s...", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// initDatabase initializes the database connection
func initDatabase(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("Database connection established successfully")
	return db, nil
}

// runMigrations runs database migrations
func runMigrations(db *gorm.DB) error {
	log.Println("Running database migrations...")

	err := db.AutoMigrate(
		&domain.Product{},
		&domain.Warehouse{},
		&domain.StockItem{},
		&domain.StockMovement{},
	)
	if err != nil {
		return fmt.Errorf("migration failed: %w", err)
	}

	log.Println("Migrations completed successfully")
	return nil
}

// setupRouter configures the Gin router with all routes
func setupRouter(
	productHandler *handlers.ProductHandler,
	warehouseHandler *handlers.WarehouseHandler,
	inventoryHandler *handlers.InventoryHandler,
	movementHandler *handlers.StockMovementHandler,
) *gin.Engine {
	router := gin.Default()

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Product routes
		products := v1.Group("/products")
		{
			products.POST("", productHandler.CreateProduct)
			products.GET("", productHandler.ListProducts)
			products.GET("/:id", productHandler.GetProduct)
			products.PUT("/:id", productHandler.UpdateProduct)
			products.DELETE("/:id", productHandler.DeleteProduct)
		}

		// Warehouse routes
		warehouses := v1.Group("/warehouses")
		{
			warehouses.POST("", warehouseHandler.CreateWarehouse)
			warehouses.GET("", warehouseHandler.ListWarehouses)
			warehouses.GET("/:id", warehouseHandler.GetWarehouse)
			warehouses.PUT("/:id", warehouseHandler.UpdateWarehouse)
			warehouses.DELETE("/:id", warehouseHandler.DeleteWarehouse)
		}

		// Inventory routes
		inventory := v1.Group("/inventory")
		{
			inventory.POST("/add", inventoryHandler.AddStock)
			inventory.POST("/remove", inventoryHandler.RemoveStock)
			inventory.POST("/adjust", inventoryHandler.AdjustStock)
			inventory.POST("/transfer", inventoryHandler.TransferStock)
			inventory.GET("/warehouse/:id", inventoryHandler.GetStockByWarehouse)
			// Register the more specific route before the generic product/:id route
			inventory.GET("/product/:product_id/warehouse/:warehouse_id", inventoryHandler.GetStockItem)
			inventory.GET("/product/id/:id", inventoryHandler.GetStockByProduct)
		}

		// Stock movement routes
		movements := v1.Group("/movements")
		{
			movements.GET("", movementHandler.ListMovements)
			movements.GET("/:id", movementHandler.GetMovement)
			movements.GET("/product/:id", movementHandler.ListMovementsByProduct)
			movements.GET("/warehouse/:id", movementHandler.ListMovementsByWarehouse)
		}
	}

	// Swagger documentation
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "warehouse-management-system",
		})
	})

	return router
}

// getEnv retrieves an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
