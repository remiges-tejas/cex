package order

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Order represents a trading order inside the matching engine.
// It is a pure domain entity and has no dependency on HTTP,
// Kafka, PostgreSQL or any external framework.
type Order struct {

	// Immutable

	ID uuid.UUID

	ClientOrderID *string

	UserID uuid.UUID

	MarketID string

	Side Side

	Type OrderType

	TimeInForce TimeInForce

	LimitPrice decimal.Decimal

	OriginalQuantity decimal.Decimal

	CreatedAt time.Time

	// Mutable

	FilledQuantity decimal.Decimal

	RemainingQuantity decimal.Decimal

	Status OrderStatus

	UpdatedAt time.Time
}
