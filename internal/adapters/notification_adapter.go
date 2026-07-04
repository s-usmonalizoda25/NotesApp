package adapters

import (
	"log/slog"
)

type NotificationAdapter interface {
	SendNotification(msg string) error
}

var _ NotificationAdapter = (*SlackNotificationAdapter)(nil)

type SlackNotificationAdapter struct {
	webhookURL string
}

func NewSlackNotificationAdapter(webhookURL string) *SlackNotificationAdapter {
	return &SlackNotificationAdapter{webhookURL: webhookURL}
}
func (s *SlackNotificationAdapter) SendNotification(msg string) error {
	slog.Info("Отправка сообщения в Slack", "message", msg, "url", s.webhookURL)
	return nil
}
