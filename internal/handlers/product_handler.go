package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"retailer/internal/services"
)

type ProductHandler struct{ service services.ProductService }

func NewProductHandler(s services.ProductService) *ProductHandler { return &ProductHandler{service: s} }

type createProductRequest struct {
	Name     string `json:"product_name" binding:"required"`
	Price    int64  `json:"price" binding:"required"`
	Quantity int64  `json:"quantity" binding:"required"`
}

func (h *ProductHandler) Create(c *gin.Context) {
	var req createProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	prod, err := h.service.Create(c, req.Name, req.Price, req.Quantity)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"id":           prod.ID,
		"product_name": prod.Name,
		"price":        prod.Price,
		"quantity":     prod.Quantity,
		"message":      "product successfully added",
	})
}

type updateProductRequest struct {
	Price    *int64 `json:"price"`
	Quantity *int64 `json:"quantity"`
}

func (h *ProductHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req updateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	prod, err := h.service.Update(c, id, req.Price, req.Quantity)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"id":           prod.ID,
		"product_name": prod.Name,
		"price":        prod.Price,
		"quantity":     prod.Quantity,
	})
}

func (h *ProductHandler) Get(c *gin.Context) {
	id := c.Param("id")
	prod, err := h.service.GetByID(c, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"id":           prod.ID,
		"product_name": prod.Name,
		"price":        prod.Price,
		"quantity":     prod.Quantity,
	})
}

func (h *ProductHandler) List(c *gin.Context) {
	prods, err := h.service.List(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	items := make([]gin.H, 0, len(prods))
	for _, p := range prods {
		items = append(items, gin.H{"id": p.ID, "product_name": p.Name, "price": p.Price, "quantity": p.Quantity})
	}
	c.JSON(http.StatusOK, gin.H{"products": items})
}
