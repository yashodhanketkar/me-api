package config

import (
	"context"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var DB *mongo.Database
var client *mongo.Client

func ConnectMongo() {
	if client != nil {
		return
	}

	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		log.Fatal("MONGO_URI is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var err error

	opts := options.Client().ApplyURI(uri).SetMaxPoolSize(5)
	client, err = mongo.Connect(opts)
	if err != nil {
		log.Fatalf("Error connecting to mongodb: %v", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		log.Fatalf("Error pinging mongodb: %v", err)
	}

	DB = client.Database("resume")
	log.Println("Connected to MongoDB")
}
