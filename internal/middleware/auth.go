package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// RequireAuth 需要Bearer Token认证
func RequireAuth(expectedToken string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    "UNAUTHORIZED",
				"message": "Missing or invalid authentication information",
			})
			c.Abort()
			return
		}

		// 检查Bearer token格式
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    "UNAUTHORIZED",
				"message": "Missing or invalid authentication information",
			})
			c.Abort()
			return
		}

		token := parts[1]
		if token != expectedToken {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    "UNAUTHORIZED",
				"message": "Missing or invalid authentication information",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireRaterID 需要X-Rater-Id头部
func RequireRaterID() gin.HandlerFunc {
	return func(c *gin.Context) {
		raterID := c.GetHeader("X-Rater-Id")
		if raterID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    "UNAUTHORIZED",
				"message": "Missing or invalid authentication information",
			})
			c.Abort()
			return
		}

		// 将raterID存储到上下文中
		c.Set("rater_id", raterID)
		c.Next()
	}
}

