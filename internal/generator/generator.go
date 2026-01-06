package generator

import (
	"math/rand"
	"time"

	"github.com/hakrsh/clickhouse-event-poc/internal/event"
)

var eventTypes = []string{
	"page_view",
	"button_click",
	"purchase",
	"login",
	"logout",
}

var platforms = []string{"ios", "android", "web"}
var countries = []string{"IN", "US", "DE"}

func randomString(n int) string {
	letters := []rune("abcdefghijklmnopqrstuvwxyz0123456789")
	b := make([]rune, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

func GenerateEvent() event.Event {
	return event.Event{
		EventTime: time.Now(),
		EventName: eventTypes[rand.Intn(len(eventTypes))],
		UserID:    uint64(rand.Intn(1_000_000)),
		SessionID: randomString(12),
		Properties: map[string]string{
			"platform": platforms[rand.Intn(len(platforms))],
			"country":  countries[rand.Intn(len(countries))],
		},
	}
}
