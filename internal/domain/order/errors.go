package order

import "errors"

var (
	ErrInvalidSide = errors.New("invalid order side")

	ErrInvalidOrderType = errors.New("invalid order type")

	ErrInvalidPrice = errors.New("invalid price")

	ErrInvalidQuantity = errors.New("invalid quantity")

	ErrInvalidMarket = errors.New("invalid market")

	ErrOrderAlreadyFilled = errors.New("order already filled")

	ErrOrderCancelled = errors.New("order already cancelled")

	ErrOrderRejected = errors.New("order rejected")

	ErrInvalidStateTransition = errors.New("invalid order state transition")

	ErrFillExceedsRemainingQuantity = errors.New("fill exceeds remaining quantity")

	ErrOrderNotActive = errors.New("order not active")

	ErrInvalidTimeInForce = errors.New("invalid time in force")
)
