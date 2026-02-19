package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/neonev/backend/pkg/response"
)

// HealthCheck godoc
// GET /health
func HealthCheck(c *gin.Context) {
	response.OK(c, gin.H{"status": "ok"})
}

// Hello godoc
// GET /api/v1/hello
func Hello(c *gin.Context) {
	name := c.DefaultQuery("name", "World")
	response.OK(c, gin.H{
		"message": "Hello, " + name + "!",
	})
}
