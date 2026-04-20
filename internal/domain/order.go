package domain

import (
	"encoding/json"
	"time"
)

const (
	StatusCreated    = "created"
	StatusProcessing = "processing"
	StatusCompleted  = "completed"
)

type Order struct {
	ID        int64           `json:"id"`
	Status    string          `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
	Payload   json.RawMessage `json:"payload"`
}

func NewOrder(payload json.RawMessage) *Order {
	now := time.Now().UTC()
	return &Order{
		Status:    StatusCreated,
		CreatedAt: now,
		UpdatedAt: now,
		Payload:   payload,
	}
}
