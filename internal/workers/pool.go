package workers

import (
	"context"
	"log"
	"os"
	"strings"
	"time"

	"github.com/akashgouda-01/eduvault-backend/internal/db"
	"github.com/akashgouda-01/eduvault-backend/internal/services"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Job struct {
	CertID   string
	FilePath string
}

var jobQueue chan Job

func StartWorkerPool(ctx context.Context, count int) {
	jobQueue = make(chan Job, 200)
	for i := 0; i < count; i++ {
		go worker(ctx, i)
	}
	log.Printf("Started %d workers", count)
}

func EnqueueJob(j Job) {
	select {
	case jobQueue <- j:
	default:
		log.Println("job queue full, dropping job")
	}
}

func worker(ctx context.Context, id int) {
	log.Printf("worker %d started", id)
	for {
		select {
		case <-ctx.Done():
			log.Printf("worker %d stopping", id)
			return
		case job := <-jobQueue:
			processCertificate(job)
		}
	}
}

func processCertificate(job Job) {
	log.Printf("processing cert %s file %s", job.CertID, job.FilePath)
	path := job.FilePath
	// If PDF convert to PNG
	if strings.HasSuffix(strings.ToLower(path), ".pdf") {
		converted, err := services.ConvertPDFToPNG(path)
		if err != nil {
			log.Printf("pdf convert failed: %v", err)
			markOCRFailed(job.CertID)
			return
		}
		defer os.Remove(converted)
		path = converted
	}
	rawText, err := services.ExtractText(path)
	oid, _ := primitive.ObjectIDFromHex(job.CertID)
	if err != nil {
		log.Printf("ocr error: %v", err)
		ec := db.GetCollection("extractions")
		_, _ = ec.InsertOne(context.Background(), bson.M{
			"certificate_id": oid,
			"raw_text":       "",
			"ocr_error":      err.Error(),
			"created_at":     time.Now(),
		})
		markOCRFailed(job.CertID)
		return
	}
	// run heuristic (or AI client) to extract fields
	fields := services.HeuristicExtractFields(rawText)

	ec := db.GetCollection("extractions")
	_, _ = ec.InsertOne(context.Background(), bson.M{
		"certificate_id": oid,
		"raw_text":       rawText,
		"fields":         fields,
		"created_at":     time.Now(),
	})

	cc := db.GetCollection("certificates")
	_, _ = cc.UpdateByID(context.Background(), oid, bson.M{"$set": bson.M{"status": "pending_review", "updated_at": time.Now()}})
}

func markOCRFailed(certID string) {
	oid, _ := primitive.ObjectIDFromHex(certID)
	cc := db.GetCollection("certificates")
	_, _ = cc.UpdateByID(context.Background(), oid, bson.M{"$set": bson.M{"status": "ocr_failed", "updated_at": time.Now()}})
}
