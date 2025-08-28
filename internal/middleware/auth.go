package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"retailer/config"
)

// RetailerAuth protects admin/retailer endpoints with a simple token: Authorization: Bearer <token>
func RetailerAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		token := strings.TrimPrefix(header, "Bearer ")
		if token != config.Get().RetailerToken {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		c.Next()
	}
}
