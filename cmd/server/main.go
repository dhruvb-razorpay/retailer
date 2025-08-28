package main

import (
	"fmt"

	"retailer/config"
	dbpkg "retailer/internal/db"
	"retailer/internal/handlers"
	"retailer/internal/models"
	"retailer/internal/repositories"
	"retailer/internal/router"
	"retailer/internal/services"
)

func main() {
	cfg := config.Load()
	db := dbpkg.Connect()

	// AutoMigrate schemas
	db.AutoMigrate(&models.Product{}, &models.Customer{}, &models.Order{})

	// Ensure created_at is valid DATETIME for orders (some MySQL configs default to 0000-00-00)
	db.Exec("ALTER TABLE orders MODIFY COLUMN created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP")

	// Wire repositories and services
	prodRepo := repositories.NewProductRepository(db)
	ordRepo := repositories.NewOrderRepository(db)
	custRepo := repositories.NewCustomerRepository(db)

	prodSvc := services.NewProductService(prodRepo)
	orderSvc := services.NewOrderService(prodRepo, ordRepo, custRepo)

	// Handlers
	prodHandler := handlers.NewProductHandler(prodSvc)
	ordHandler := handlers.NewOrderHandler(orderSvc, db)
	custHandler := handlers.NewCustomerHandler(orderSvc)

	r := router.Setup(db, prodHandler, ordHandler, custHandler)
	_ = r.Run(fmt.Sprintf(":%s", cfg.Port))
}
