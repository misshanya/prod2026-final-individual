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
	ID        uuid.UUID
	Name      string
	Type      string
	EventType string
	Config    json.RawMessage
	Enabled   bool
}

type NotificationChannelTelegramConfig struct {
	Token  string `json:"token"`
	ChatID string `json:"chat_id"`
}

type NotificationSlackConfig struct {
	WebhookURL string `json:"webhook_url"`
}
