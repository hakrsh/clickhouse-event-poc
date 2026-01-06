package main

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/hakrsh/clickhouse-event-poc/internal/generator"

	"github.com/segmentio/kafka-go"
)

func main() {
	writer := kafka.NewWriter(kafka.WriterConfig{
		Brokers: []string{"localhost:9092"},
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
