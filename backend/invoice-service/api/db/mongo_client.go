package db

import (
	"context"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func ConnectMongo() (*mongo.Client, context.Context, context.CancelFunc, error) {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		// Fallback with proper auth source
		uri = "mongodb://admin:password@mongo:27017/?authSource=admin"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		cancel()
		return nil, nil, nil, err
	}

	// Ping to ensure connection is established
	if err := client.Ping(ctx, nil); err != nil {
		cancel()
		return nil, nil, nil, err
	}

	log.Println("Connected to MongoDB")
	return client, ctx, cancel, nil
}
