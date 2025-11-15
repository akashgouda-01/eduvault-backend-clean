package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/gin-gonic/gin"

	"github.com/akashgouda-01/eduvault-backend/internal/api"
	"github.com/akashgouda-01/eduvault-backend/internal/db"
	"github.com/akashgouda-01/eduvault-backend/internal/workers"
)

func main() {
	_ = godotenv.Load() // loads .env if present

	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		log.Fatal("MONGO_URI not set")
	}

	_, err := db.Connect(mongoURI)
	if err != nil {
		log.Fatalf("mongo connect error: %v", err)
	}

	// make ensure upload dir
	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./uploads"
	}
	_ = os.MkdirAll(uploadDir, 0755)

	// start workers
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go workers.StartWorkerPool(ctx, 3)

	// gin
	r := gin.Default()
	api.RegisterRoutes(r)

	// print registered routes (helpful)
	for _, rt := range r.Routes() {
		log.Printf("ROUTE %s %s -> %s", rt.Method, rt.Path, rt.Handler)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// run server
	go func() {
		if err := r.Run(":" + port); err != nil {
			log.Fatalf("server error: %v", err)
		}
	}()

	// wait for interrupt
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down")
}
