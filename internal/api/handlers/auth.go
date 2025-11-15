package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Login(c *gin.Context) {
	var b struct {
		Email string `json:"email"`
		Pass  string `json:"password"`
	}
	_ = c.BindJSON(&b)
	// dev stub token
	c.JSON(http.StatusOK, gin.H{"token": "dev-token", "user": gin.H{"email": b.Email, "role": "student"}})
}

func Register(c *gin.Context) {
	
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
