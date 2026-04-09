package models

import (
	"encoding/json"
	"time"
)

type Event struct {
	ID            string          `json:"id" db:"id"`                         // event id (UUID)
	AggregateID   string          `json:"aggregate_id" db:"aggregate_id"`     // entity id (user_id, order_id)
	AggregateType string          `json:"aggregate_type" db:"aggregate_type"` // user, order, payment
	Type          string          `json:"type" db:"type"`                     // user.created, order.placed
	Version       int             `json:"version" db:"version"`               // schema version
	Sequence      int64           `json:"sequence" db:"sequence"`             // ordering per aggregate
	Source        string          `json:"source" db:"source"`                 // service name
	Timestamp     time.Time       `json:"timestamp" db:"timestamp"`
	CorrelationID string          `json:"correlation_id" db:"correlation_id"`
	CausationID   string          `json:"causation_id" db:"causation_id"` // parent event
	Data          json.RawMessage `json:"data" db:"data"`
	Metadata      Metadata        `json:"metadata" db:"metadata"`
}

type Metadata struct {
	Headers       map[string]string `json:"headers" db:"headers"`
	CorrelationID string            `json:"correlation_id" db:"correlation_id"`
}
