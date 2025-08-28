package router

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"retailer/internal/handlers"
	"retailer/internal/middleware"
)

func Setup(db *gorm.DB, productHandler *handlers.ProductHandler, orderHandler *handlers.OrderHandler, customerHandler *handlers.CustomerHandler) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(middleware.RecoveryWithJSON())

	// Public APIs
	r.POST("/product", productHandler.Create)
	r.PATCH("/product/:id", productHandler.Update)
	r.GET("/product/:id", productHandler.Get)
	r.GET("/products", productHandler.List)

	r.POST("/order", orderHandler.Place)
	r.GET("/order/:id", orderHandler.Get)
	r.GET("/customers/:id/orders", customerHandler.OrderHistory)

	// Retailer view - protect with token
	admin := r.Group("/retailer")
	admin.Use(middleware.RetailerAuth())
	admin.GET("/orders", orderHandler.ListAll)

	return r
}
