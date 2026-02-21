package notifications

import (
	"context"
	"encoding/json"
	"log/slog"
	"prod3-2026/internal/models"
	"time"
)

type sender interface {
	Send(ctx context.Context, payload string, config json.RawMessage) error
}

func (s *Service) ProcessNotifications(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	s.workerWg.Add(1)
	defer s.workerWg.Done()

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
	case "slack":
		return s.slackSender
	default:
		return nil
	}
}

func (s *Service) StopWorker() {
	s.workerWg.Wait()
}
