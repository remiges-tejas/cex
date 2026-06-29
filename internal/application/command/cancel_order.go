package command

import (
	"time"

	"github.com/google/uuid"
)

type CancelOrderCommand struct {
	RequestID uuid.UUID

	UserID uuid.UUID

	OrderID uuid.UUID

	ReceivedAt time.Time
}
