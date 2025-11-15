package handlers

import (
	"context"
	"net/http"
	"os"
	"path"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/akashgouda-01/eduvault-backend/internal/db"
	"github.com/akashgouda-01/eduvault-backend/internal/models"
	"github.com/akashgouda-01/eduvault-backend/internal/workers"
)

func Upload(c *gin.Context) {
	userID := c.GetHeader("X-User-Id")
	if userID == "" {
		userID = "dev-user-id"
	}

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file required"})
		return
	}

	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./uploads"
	}
	_ = os.MkdirAll(uploadDir, 0755)

	filename := uuid.New().String() + "_" + file.Filename
	dst := path.Join(uploadDir, filename)

	if err := c.SaveUploadedFile(file, dst); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "save failed"})
		return
	}

	now := time.Now()
	cert := models.Certificate{
		ID:         primitive.NewObjectID(),
		UploaderID: primitive.NewObjectID(), // dev stub
		FilePath:   dst,
		Status:     "processing",
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	col := db.GetCollection("certificates")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err = col.InsertOne(ctx, cert)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "db insert failed"})
		return
	}

	workers.EnqueueJob(workers.Job{CertID: cert.ID.Hex(), FilePath: dst})

	c.JSON(http.StatusOK, gin.H{"certificate_id": cert.ID.Hex(), "status": cert.Status})
}
