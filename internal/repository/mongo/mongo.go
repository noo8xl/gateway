package mongo

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoService struct {
	client *mongo.Client
	db     *mongo.Database
}

func New() *MongoService {

	client := connectClient()
	if client == nil {
		log.Fatal("failed to start: got an empty mongo service instance")
		return nil
	}

	return client
}

func connectClient() *MongoService {

	user := os.Getenv("LOG_DB_USER")
	pwd := os.Getenv("LOG_DB_PASSWORD")
	dbName := os.Getenv("LOG_DB_NAME")

	uri := fmt.Sprintf("mongodb://%s:%s@localhost:%s", user, pwd, "27017")
	clientOptions := options.
		Client().
		ApplyURI(uri).
		SetMaxPoolSize(50).
		SetMinPoolSize(10).
		SetMaxConnIdleTime(5 * time.Minute)

	client, err := mongo.Connect(context.Background(), clientOptions)
	if err != nil {
		log.Fatalf("cannot connect to the mongo: %v", err)
		return nil
	}

	return &MongoService{
		client: client,
		db:     client.Database(dbName),
	}
}

func (s *MongoService) Ping() error {
	err := s.client.Ping(context.Background(), nil)
	if err != nil {
		return err
	}

	return nil
}

func (s *MongoService) Disconnect() error {
	err := s.client.Disconnect(context.Background())
	if err != nil {
		return err
	}
	return nil
}
