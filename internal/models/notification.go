package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Notification struct {
	ID        uuid.UUID
	EventType string
	Payload   string
	Status    string
	CreatedAt time.Time
}

type NotificationChannel struct {
	ID      uuid.UUID
	Type    string
	Config  json.RawMessage
	Enabled bool
}

type NotificationChannelTelegramConfig struct {
	Token  string `json:"token"`
	ChatID int64  `json:"chat_id"`
}
