package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func AdminAnalytics(c *gin.Context) {
	// stub - return counts
	c.JSON(http.StatusOK, gin.H{"users": 0, "certificates": 0})
}

func AdminExportExcel(c *gin.Context) {
	// stub - implement excelization later
	c.JSON(http.StatusOK, gin.H{"ok": true, "message": "export started (stub)"})
}
