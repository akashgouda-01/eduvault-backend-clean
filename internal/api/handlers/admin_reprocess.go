package handlers

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/akashgouda-01/eduvault-backend/internal/db"
	"github.com/akashgouda-01/eduvault-backend/internal/workers"
)

func ReprocessCertificate(c *gin.Context) {
	id := c.Param("id")
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid id"})
		return
	}
	coll := db.GetCollection("certificates")
	var cert bson.M
	if err := coll.FindOne(context.Background(), bson.M{"_id": oid}).Decode(&cert); err != nil {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}
	fp, _ := cert["file_path"].(string)
	_, _ = coll.UpdateByID(context.Background(), oid, bson.M{"$set": bson.M{"status": "processing", "updated_at": time.Now()}})
	workers.EnqueueJob(workers.Job{CertID: id, FilePath: fp})
	c.JSON(200, gin.H{"ok": true})
}
