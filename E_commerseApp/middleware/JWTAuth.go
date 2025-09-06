package middleware

import (
	"ecomApp/models"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte(os.Getenv("SECRET_KEY"))

func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer") {
			c.JSON(http.StatusUnauthorized, gin.H{
				"Error": "Header Missing!!!",
			})
			c.Abort()
			return
		}
		tokenStr := strings.TrimPrefix(header, "Bearer")
		token, err := jwt.ParseWithClaims(tokenStr, &models.Claims{}, func(t *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{
				"Error": "Expired Token",
			})
			c.Abort()
			return
		}
		claims := token.Claims.(*models.Claims)
		c.Set("user_id", claims.UserId)
		c.Set("email", claims.Email)
		c.Set("role", claims.Role)
		c.Next()
	}
}

func RoleMiddleware(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleRaw, _ := c.Get("role")
		role := roleRaw.(string)

		for _, r := range allowedRoles {
			if role == r {
				c.Next()
				return
			}
		}
		c.JSON(http.StatusForbidden, gin.H{
			"Error": "Insuficient Role",
		})
		c.Abort()
	}
}

func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusBadRequest, gin.H{
				"Error": "Unauthorized",
			})
			c.Abort()
			return
		}
		if role.(string) != "admin" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"Error": "Admins Only",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}
