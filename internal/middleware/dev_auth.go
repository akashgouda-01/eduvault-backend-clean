package middleware

import "github.com/gin-gonic/gin"

func DevAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if u := c.GetHeader("X-User-Id"); u != "" {
			c.Set("user_id", u)
		} else {
			c.Set("user_id", "dev-user-id")
		}
		c.Next()
	}
}
