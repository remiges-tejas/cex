package order

import "github.com/shopspring/decimal"

func (o *Order) Validate() error {

	// Market

	if o.MarketID == "" {
		return ErrInvalidMarket
	}

	// Side

	if !o.Side.IsValid() {
		return ErrInvalidSide
	}

	// Order Type

	if !o.Type.IsValid() {
		return ErrInvalidOrderType
	}

	// Time In Force

	if !o.TimeInForce.IsValid() {
		return ErrInvalidTimeInForce
	}

	// Quantity

	if o.OriginalQuantity.LessThanOrEqual(decimal.Zero) {
		return ErrInvalidQuantity
	}

	// Price

	switch o.Type {

	case OrderTypeLimit:

		if o.LimitPrice.LessThanOrEqual(decimal.Zero) {
			return ErrInvalidPrice
		}

	case OrderTypeMarket:
		// Market orders don't require a limit price.

	default:
		return ErrInvalidOrderType
	}

	return nil
}
