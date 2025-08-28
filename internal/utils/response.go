package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

func RespondJSON(c *gin.Context, status int, data interface{}) {
	c.JSON(status, data)
}

func RespondError(c *gin.Context, status int, err error, message string) {
	if message == "" && err != nil {
		message = err.Error()
	}
	c.JSON(status, ErrorResponse{Error: http.StatusText(status), Message: message})
}
