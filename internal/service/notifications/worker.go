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

type sender interface {
	Send(ctx context.Context, payload string, config json.RawMessage) error
}

func (s *Service) ProcessNotifications(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			notifications, err := s.repo.GetPending(ctx)
			if err != nil {
				slog.Default().Error("failed to get pending notifications", "err", err.Error())
				continue
			}

			channels, err := s.repo.GetChannels(ctx)
			if err != nil {
				slog.Default().Error("failed to get notification channels", "err", err.Error())
				continue
			}

			for _, notification := range notifications {
				s.processSingleNotification(ctx, notification, channels)
			}
		}
	}
}

func (s *Service) processSingleNotification(ctx context.Context, notification *models.Notification, channels []*models.NotificationChannel) {
	for _, ch := range channels {
		sender := s.getSender(ch.Type)
		if sender == nil {
			slog.Default().Error("no sender found for channel type", "type", ch.Type)
			continue
		}

		if ch.EventType != notification.EventType {
			continue
		}

		err := sender.Send(ctx, notification.Payload, ch.Config)
		if err != nil {
			slog.Default().Error("failed to send notification", "err", err.Error(), "channel", ch.Name)
			continue
		}

		slog.Default().Info("notification sent successfully", "channel", ch.Name, "notification_id", notification.ID)
	}

	err := s.repo.ChangeNotificationStatus(ctx, notification.ID, "sent")
	if err != nil {
		slog.Default().Error("failed to update notification status", "err", err.Error(), "notification_id", notification.ID)
	}
}

func (s *Service) getSender(channelType string) sender {
	switch channelType {
	case "telegram":
		return s.tgSender
	default:
		return nil
	}
}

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
