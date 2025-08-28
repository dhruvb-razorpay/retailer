package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"retailer/internal/services"
)

type CustomerHandler struct{ service services.OrderService }

func NewCustomerHandler(s services.OrderService) *CustomerHandler {
	return &CustomerHandler{service: s}
}

// GET /customers/:id/orders
func (h *CustomerHandler) OrderHistory(c *gin.Context) {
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
