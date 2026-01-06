package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"time"

	clickhousewriter "github.com/hakrsh/clickhouse-event-poc/internal/clickhouse"
	"github.com/hakrsh/clickhouse-event-poc/internal/event"

	"github.com/segmentio/kafka-go"
)

const (
	batchSize   = 1000
	flushPeriod = 2 * time.Second
)

func main() {
	host := os.Getenv("KAFKA_BROKER")
	if host == "" {
		log.Fatal("KAFKA_BROKER is not set")
	}
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{host},
		Topic:   "events",
		GroupID: "clickhouse-consumer",
	})
	defer reader.Close()

	writer, err := clickhousewriter.NewWriter()
	if err != nil {
		log.Fatal(err)
	}

	ticker := time.NewTicker(flushPeriod)
	defer ticker.Stop()

	count := 0

	for {
		select {
		case <-ticker.C:
			if err := writer.Flush(); err != nil {
				log.Println("flush error:", err)
			} else {
				log.Println("flushed to clickhouse (timer)")
			}
			count = 0

		default:
			msg, err := reader.ReadMessage(context.Background())
			if err != nil {
				log.Fatal(err)
			}

			var e event.Event
			if err := json.Unmarshal(msg.Value, &e); err != nil {
				log.Println("json error:", err)
				continue
			}

			log.Println("consumed event:", e)

			if err := writer.Append(e); err != nil {
				log.Println("append error:", err)
				continue
			}

			count++
			if count >= batchSize {
				if err := writer.Flush(); err != nil {
					log.Println("flush error:", err)
				} else {
					log.Println("flushed to clickhouse (batch)")
				}
				count = 0
			}
		}
	}
}
