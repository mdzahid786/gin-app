package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Success(c *gin.Context, data gin.H) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "",
		"data":    data,
	})
}

func Error(c *gin.Context, status int, message string, details any) {
	c.JSON(status, gin.H{
		"status":  "error",
		"message": message,
		"details": details,
	})
}
