package api

import (
	"github.com/gin-gonic/gin"

	"github.com/akashgouda-01/eduvault-backend/internal/api/handlers"
	"github.com/akashgouda-01/eduvault-backend/internal/middleware"
)

func RegisterRoutes(r *gin.Engine) {
	// public auth
	r.POST("/auth/login", handlers.Login)
	r.POST("/auth/register", handlers.Register)

	// API base
	api := r.Group("/api")
	api.Use(middleware.DevAuth()) // dev-only auth middleware

	// student actions
	api.POST("/upload", handlers.Upload)
	api.GET("/certificates/:id", handlers.GetCertificate)
	api.GET("/certificates", handlers.ListCertificates)

	// faculty actions
	faculty := api.Group("/faculty")
	{
		faculty.GET("/pending", handlers.FacultyPending)
		faculty.POST("/:id/verify", handlers.Verify)
	}

	// admin
	admin := api.Group("/admin")
	{
		admin.GET("/analytics", handlers.AdminAnalytics)
		admin.POST("/export/excel", handlers.AdminExportExcel)
		admin.POST("/reprocess/:id", handlers.ReprocessCertificate)
	}
}
