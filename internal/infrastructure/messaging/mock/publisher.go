package mock

import (
	"context"
	"log/slog"
)

type Publisher struct {
	logger *slog.Logger
}

func NewPublisher(logger *slog.Logger) *Publisher {
	return &Publisher{
		logger: logger,
	}
}

func (p *Publisher) Publish(
	ctx context.Context,
	topic string,
	message any,
) error {

	p.logger.Info(
		"command published",
		slog.String("topic", topic),
		slog.Any("message", message),
	)

	return nil
}
