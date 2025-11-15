package db

import (
	"context"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var Client *mongo.Client

func DBName() string {
	if v := os.Getenv("DB_NAME"); v != "" {
		return v
	}
	return "eduvault"
}

func Connect(uri string) (*mongo.Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	clientOpts := options.Client().ApplyURI(uri)
	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		return nil, err
	}
	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}
	Client = client
	log.Printf("Connected to MongoDB (%s)", uri)
	return client, nil
}

func GetCollection(name string) *mongo.Collection {
	if Client == nil {
		log.Fatal("mongo client nil; call db.Connect first")
	}
	return Client.Database(DBName()).Collection(name)
}

func Disconnect(ctx context.Context) error {
	if Client == nil {
		return nil
	}
	return Client.Disconnect(ctx)
}
