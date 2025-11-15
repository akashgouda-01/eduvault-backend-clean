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

func GetCertificate(c *gin.Context) {
	id := c.Param("id")
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	col := db.GetCollection("certificates")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var cert models.Certificate
	if err := col.FindOne(ctx, bson.M{"_id": oid}).Decode(&cert); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, cert)
}

func ListCertificates(c *gin.Context) {
	col := db.GetCollection("certificates")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cur, err := col.Find(ctx, bson.M{})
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
	c.JSON(http.StatusOK, gin.H{"certificates": list})
}
