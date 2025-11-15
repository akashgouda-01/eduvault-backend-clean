package middleware

import "github.com/gin-gonic/gin"

func RBAC(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// stub for hack: allow all
		c.Next()
	}
}
