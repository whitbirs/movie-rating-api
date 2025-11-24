package middleware

import (
	"movie-rating-api/models"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

// BearerAuth 验证 Bearer Token
func BearerAuth() gin.HandlerFunc {
	expectedToken := os.Getenv("AUTH_TOKEN")
	if expectedToken == "" {
		// 如果没有配置 AUTH_TOKEN，允许所有请求
		return func(c *gin.Context) {
			c.Next()
		}
	}

	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, models.Error{
				Code:    "UNAUTHORIZED",
				Message: "Missing or invalid authentication information",
			})
			c.Abort()
			return
		}

		// 提取 Bearer Token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, models.Error{
				Code:    "UNAUTHORIZED",
				Message: "Missing or invalid authentication information",
			})
			c.Abort()
			return
		}

		token := parts[1]
		if token != expectedToken {
			c.JSON(http.StatusUnauthorized, models.Error{
				Code:    "UNAUTHORIZED",
				Message: "Missing or invalid authentication information",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RaterIDAuth 验证 X-Rater-Id 头
func RaterIDAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		raterID := c.GetHeader("X-Rater-Id")
		if raterID == "" {
			c.JSON(http.StatusUnauthorized, models.Error{
				Code:    "UNAUTHORIZED",
				Message: "Missing or invalid authentication information",
			})
			c.Abort()
			return
		}

		c.Set("raterId", raterID)
		c.Next()
	}
}
