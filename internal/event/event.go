package event

import "time"

type Event struct {
	EventTime  time.Time         `json:"event_time"`
	EventName  string            `json:"event_name"`
	UserID     uint64            `json:"user_id"`
	SessionID  string            `json:"session_id"`
	Properties map[string]string `json:"properties"`
}
