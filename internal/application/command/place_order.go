package command

import (
	"cex/internal/domain/order"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type PlaceOrderCommand struct {
	RequestID uuid.UUID

	ClientOrderID *string

	UserID uuid.UUID

	MarketID string

	Side order.Side

	OrderType order.OrderType

	TimeInForce order.TimeInForce

	LimitPrice decimal.Decimal

	Quantity decimal.Decimal

	ReceivedAt time.Time
}
