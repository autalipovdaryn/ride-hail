package models

import "time"

type OutboxEvent struct {
	ID         int64
	EventType  string
	RoutingKey string
	Payload    []byte
	Status     string
	Attempts   int
	NextRetry  time.Time
}

const (
	OutboxEventStatusPENDING = "PENDING"
	OutboxEventStatusSENT    = "SENT"
)
