package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/akashgouda-01/eduvault-backend/internal/db"
	"github.com/akashgouda-01/eduvault-backend/internal/models"
)

func FacultyPending(c *gin.Context) {
	col := db.GetCollection("certificates")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cur, err := col.Find(ctx, bson.M{"status": "pending_review"})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "db find failed"})
		return
	}
	defer cur.Close(ctx)
	var list []models.Certificate
	for cur.Next(ctx) {
		var cert models.Certificate
		_ = cur.Decode(&cert)
		list = append(list, cert)
	}
	c.JSON(http.StatusOK, gin.H{"pending": list})
}

func Verify(c *gin.Context) {
	id := c.Param("id")
	var body struct {
		Status  string `json:"status"`
		Comment string `json:"comment"`
	}
	if err := c.BindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad payload"})
		return
	}
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ver := models.Verification{
		ID:            primitive.NewObjectID(),
		CertificateID: oid,
		VerifierID:    primitive.NewObjectID(),
		Status:        body.Status,
		Comment:       body.Comment,
		VerifiedAt:    time.Now(),
	}
	vc := db.GetCollection("verifications")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err = vc.InsertOne(ctx, ver)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "insert verification failed"})
		return
	}
	cc := db.GetCollection("certificates")
	_, err = cc.UpdateByID(ctx, oid, bson.M{"$set": bson.M{"status": body.Status, "updated_at": time.Now()}})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "update cert failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}
