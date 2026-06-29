package service

import (
	"cex/internal/application/command"
	"cex/internal/application/topics"
	"cex/internal/infrastructure/messaging"
	"context"
)

type OrderService interface {
	PlaceOrder(
		ctx context.Context,
		cmd command.PlaceOrderCommand,
	) error

	CancelOrder(
		ctx context.Context,
		cmd command.CancelOrderCommand,
	) error
}

type orderService struct {
	publisher messaging.CommandPublisher
}

func NewOrderService(publisher messaging.CommandPublisher) OrderService {
	return &orderService{
		publisher: publisher,
	}

}

func (s *orderService) PlaceOrder(
	ctx context.Context,
	cmd command.PlaceOrderCommand,
) error {

	return s.publisher.Publish(
		ctx,
		"order.place",
		cmd,
	)

}

func (s *orderService) CancelOrder(
	ctx context.Context,
	cmd command.CancelOrderCommand,
) error {

	return s.publisher.Publish(
		ctx,
		topics.OrderCancel,
		cmd,
	)
}
