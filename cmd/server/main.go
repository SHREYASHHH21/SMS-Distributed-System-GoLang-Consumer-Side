package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"sms-store/internal/config"
	"sms-store/internal/handler"
	"sms-store/internal/kafka"
	"sms-store/internal/repository"
	"sms-store/internal/server"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using OS env")
	}

	cfg := config.Load()
	fmt.Println("MONGO_URI =", os.Getenv("MONGO_URI"))

	client, err := mongo.Connect(
		context.Background(),
		options.Client().ApplyURI(cfg.MongoURI),
	)
	if err != nil {
		log.Fatal(err)
	}

	collection := client.
		Database(cfg.MongoDB).
		Collection(cfg.MongoCollection)
	// defer client.Disconnect(context.Background())

	repo := repository.NewMessageRepo(collection)

	kafka.StartConsumer(
		[]string{cfg.KafkaBroker},
		cfg.KafkaTopic,
		repo,
	)

	newHandler := handler.NewMessageHandler(repo)
	server.RegisterRoutes(newHandler)

	log.Println("HTTP server running on :" + cfg.HttpPort)
	log.Fatal(http.ListenAndServe(":"+cfg.HttpPort, nil))
}
