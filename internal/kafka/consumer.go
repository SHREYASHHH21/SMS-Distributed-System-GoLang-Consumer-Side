package kafka

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"sms-store/internal/model"
	"sms-store/internal/repository"

	"github.com/segmentio/kafka-go"
)

func StartConsumer(brokers []string, topic string, repo *repository.MessageRepo) {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: brokers,
		Topic:   topic,
		GroupID: "test-consumer-group",
	})

	log.Println("Kafka consumer started")

	go func() {
		for {
			msg, err := reader.ReadMessage(context.Background())
			if err != nil {
				log.Println("Kafka read error:", err)
				continue
			}

			var sms model.Msg
			if err := json.Unmarshal(msg.Value, &sms); err != nil {
				log.Println("Unmarshal error:", err)
				continue
			}

			sms.CreatedAt = time.Now()
			log.Printf("Parsed message: %+v", sms)

			if err := repo.InsertMsg(context.Background(), sms); err != nil {
				log.Println("Mongo insert error:", err)
			}
		}
	}()
}
