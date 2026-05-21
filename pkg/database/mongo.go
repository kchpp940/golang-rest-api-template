package database

import (
	"context"
	"fmt"
	"time"

	"golang-rest-api-template/pkg/config"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// SetupMongoDB connects to MongoDB using the provided MongoConfig and returns
// the application logs collection.
func SetupMongoDB(cfg *config.MongoConfig) (*mongo.Collection, error) {
	if cfg == nil {
		return nil, fmt.Errorf("mongo: nil config")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(cfg.URI)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("mongo connect: %w", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, fmt.Errorf("mongo ping: %w", err)
	}

	return client.Database("logging").Collection("logs"), nil
}
