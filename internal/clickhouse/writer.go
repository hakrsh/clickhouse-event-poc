package clickhousewriter

import (
	"context"
	"log"
	"os"

	"github.com/hakrsh/clickhouse-event-poc/internal/event"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

type Writer struct {
	conn  clickhouse.Conn
	batch driver.Batch
	count int
}

func NewWriter() (*Writer, error) {
	host := os.Getenv("CLICKHOUSE_HOST")
	if host == "" {
		log.Fatal("CLICKHOUSE_HOST is not set")
	}
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{host},
		Auth: clickhouse.Auth{
			Database: "analytics",
			Username: "default",
		},
	})
	if err != nil {
		return nil, err
	}

	batch, err := conn.PrepareBatch(context.Background(),
		"INSERT INTO analytics.events")
	if err != nil {
		return nil, err
	}

	return &Writer{conn: conn, batch: batch}, nil
}

func (w *Writer) Append(e event.Event) error {
	w.count++
	return w.batch.Append(
		e.EventTime,
		e.EventName,
		e.UserID,
		e.SessionID,
		e.Properties,
	)
}

func (w *Writer) Flush() error {
	if w.count == 0 {
		return nil
	}
	err := w.batch.Send()
	if err != nil {
		return err
	}
	w.count = 0
	w.batch, _ = w.conn.PrepareBatch(context.Background(),
		"INSERT INTO analytics.events")
	return nil
}
