package messaging

import "context"

type CommandPublisher interface {
	Publish(
		ctx context.Context,
		topic string,
		message any,
	) error
}
