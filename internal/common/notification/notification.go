package notification

import (
	"context"
	"fmt"

	"go.uber.org/zap"
)

type NotificationService interface {
	SendEmail(ctx context.Context, to, subject, body string) error
	SendSMS(ctx context.Context, to, message string) error
}

type notificationServiceImpl struct {
	logger *zap.Logger
}

func NewNotificationService(logger *zap.Logger) NotificationService {
	return &notificationServiceImpl{logger: logger}
}

func (s *notificationServiceImpl) SendEmail(ctx context.Context, to, subject, body string) error {
	s.logger.Info("sending email", zap.String("to", to), zap.String("subject", subject))
	// In a real app, integrate with SendGrid, AWS SES, etc.
	fmt.Printf("EMAIL to %s: [%s] %s\n", to, subject, body)
	return nil
}

func (s *notificationServiceImpl) SendSMS(ctx context.Context, to, message string) error {
	s.logger.Info("sending SMS", zap.String("to", to))
	// In a real app, integrate with Twilio, etc.
	fmt.Printf("SMS to %s: %s\n", to, message)
	return nil
}
