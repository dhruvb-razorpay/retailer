package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RecoveryWithJSON recovers from panics and returns JSON error
func RecoveryWithJSON() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			}
		}()
		c.Next()
	}
}
