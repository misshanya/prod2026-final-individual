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

type slackSender struct {
	client *http.Client
}

func NewSlackSender() *slackSender {
	return &slackSender{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type slackPayload struct {
	Text string `json:"text"`
}

func (s *slackSender) Send(ctx context.Context, payload string, config json.RawMessage) error {
	var slackConfig models.NotificationSlackConfig
	err := json.Unmarshal(config, &slackConfig)
	if err != nil {
		return err
	}

	if slackConfig.WebhookURL == "" {
		return fmt.Errorf("webhook url is empty")
	}

	reqPayload := slackPayload{
		Text: payload,
	}
	body, err := json.Marshal(reqPayload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, slackConfig.WebhookURL, bytes.NewBuffer(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send slack message: %w", err)
	}
	defer func() {
		err := resp.Body.Close()
		if err != nil {
			slog.Default().Error("failed to close response body", "err", err.Error())
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("slack API returned non-200 status: %d", resp.StatusCode)
	}

	return nil
}
