package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Profile(c *gin.Context) {
	email, _ := c.Get("email")
	role, _ := c.Get("role")
	c.JSON(http.StatusOK, gin.H{
		"message": "Welcome to your profile",
		"email":   email,
		"role":    role,
	})
}

func Admin(c *gin.Context) {
	email, _ := c.Get("email")
	c.JSON(http.StatusOK, gin.H{
		"message": "Welcome, Admin!!!",
		"email":   email,
	})
}
