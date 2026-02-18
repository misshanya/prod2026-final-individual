package notifications

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"prod3-2026/internal/models"
	"time"
)

type tgSender struct {
	client *http.Client
}

func NewTelegramSender() *tgSender {
	return &tgSender{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type tgPayload struct {
	ChatID string `json:"chat_id"`
	Text   string `json:"text"`
}

func (s *tgSender) Send(ctx context.Context, payload string, config json.RawMessage) error {
	var tgConfig models.NotificationChannelTelegramConfig
	err := json.Unmarshal(config, &tgConfig)
	if err != nil {
		return err
	}

	if tgConfig.Token == "" || tgConfig.ChatID == "" {
		return fmt.Errorf("telegram token or chat id is empty")
	}

	reqPayload := tgPayload{
		ChatID: tgConfig.ChatID,
		Text:   payload,
	}
	body, err := json.Marshal(reqPayload)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", tgConfig.Token)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send telegram message: %w", err)
	}
	defer func() {
		err := resp.Body.Close()
		if err != nil {
			slog.Default().Error("failed to close response body", "err", err.Error())
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("telegram API returned non-200 status: %d", resp.StatusCode)
	}

	return nil
}
