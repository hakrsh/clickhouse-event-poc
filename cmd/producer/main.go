package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/hakrsh/clickhouse-event-poc/internal/generator"

	"github.com/segmentio/kafka-go"
)

func main() {
	host := os.Getenv("KAFKA_BROKER")
	if host == "" {
		log.Fatal("KAFKA_BROKER is not set")
	}
	writer := kafka.NewWriter(kafka.WriterConfig{
		Brokers: []string{host},
		Topic:   "events",
	})

	defer writer.Close()

	for {
		event := generator.GenerateEvent()
		data, _ := json.Marshal(event)

		err := writer.WriteMessages(
			context.Background(),
			kafka.Message{Value: data},
		)
		if err != nil {
			log.Println("kafka write error:", err)
		}
		log.Println(string(data))
		time.Sleep(10 * time.Millisecond) // ~100 events/sec
	}
}
