package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"retailer/internal/services"
)

type OrderHandler struct {
	service services.OrderService
	db      *gorm.DB
}

func NewOrderHandler(s services.OrderService, db *gorm.DB) *OrderHandler {
	return &OrderHandler{service: s, db: db}
}

type placeOrderRequest struct {
	CustomerID string `json:"customer_id" binding:"required"`
	ProductID  string `json:"product_id" binding:"required"`
	Quantity   int64  `json:"quantity" binding:"required"`
}

func (h *OrderHandler) Place(c *gin.Context) {
	var req placeOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	ord, err := h.service.PlaceOrder(c, h.db, req.CustomerID, req.ProductID, req.Quantity)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": ord.ID, "product_id": ord.ProductID, "quantity": ord.Quantity, "status": ord.Status})
}

func (h *OrderHandler) Get(c *gin.Context) {
	id := c.Param("id")
	ord, err := h.service.GetByID(c, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": ord.ID, "product_id": ord.ProductID, "quantity": ord.Quantity, "status": ord.Status})
}

func (h *OrderHandler) ListByCustomer(c *gin.Context) {
	id := c.Param("id")
	orders, err := h.service.ListByCustomer(c, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	resp := make([]gin.H, 0, len(orders))
	for _, o := range orders {
		resp = append(resp, gin.H{"id": o.ID, "product_id": o.ProductID, "quantity": o.Quantity, "status": o.Status})
	}
	c.JSON(http.StatusOK, gin.H{"orders": resp})
}

func (h *OrderHandler) ListAll(c *gin.Context) {
	orders, err := h.service.ListAll(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	resp := make([]gin.H, 0, len(orders))
	for _, o := range orders {
		resp = append(resp, gin.H{"id": o.ID, "customer_id": o.CustomerID, "product_id": o.ProductID, "quantity": o.Quantity, "status": o.Status})
	}
	c.JSON(http.StatusOK, gin.H{"orders": resp})
}
