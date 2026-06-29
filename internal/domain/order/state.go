package order

import (
	"time"

	"github.com/shopspring/decimal"
)

var validTransitions = map[OrderStatus]map[OrderStatus]struct{}{
	OrderStatusPending: {
		OrderStatusOpen:     {},
		OrderStatusRejected: {},
	},

	OrderStatusOpen: {
		OrderStatusPartiallyFilled: {},
		OrderStatusFilled:          {},
		OrderStatusCancelled:       {},
	},

	OrderStatusPartiallyFilled: {
		OrderStatusFilled:    {},
		OrderStatusCancelled: {},
	},
}

func (o *Order) changeStatus(next OrderStatus) error {

	allowed, ok := validTransitions[o.Status]

	if !ok {
		return ErrInvalidStateTransition
	}

	if _, ok := allowed[next]; !ok {
		return ErrInvalidStateTransition
	}

	o.Status = next
	o.UpdatedAt = time.Now().UTC()

	return nil
}

func (o *Order) Accept() error {
	return o.changeStatus(OrderStatusOpen)
}

func (o *Order) Cancel() error {
	return o.changeStatus(OrderStatusCancelled)
}

func (o *Order) Reject() error {
	return o.changeStatus(OrderStatusRejected)
}

func (o *Order) IsActive() bool {
	switch o.Status {
	case OrderStatusOpen, OrderStatusPartiallyFilled:
		return true
	default:
		return false
	}
}
func (o *Order) ApplyFill(qty decimal.Decimal) error {

	if !o.IsActive() {
		return ErrOrderNotActive
	}

	if qty.LessThanOrEqual(decimal.Zero) {
		return ErrInvalidQuantity
	}

	if qty.GreaterThan(o.RemainingQuantity) {
		return ErrFillExceedsRemainingQuantity
	}

	remaining := o.RemainingQuantity.Sub(qty)

	nextState := OrderStatusPartiallyFilled

	if remaining.IsZero() {
		nextState = OrderStatusFilled
	}

	if err := o.changeStatus(nextState); err != nil {
		return err
	}

	o.FilledQuantity = o.FilledQuantity.Add(qty)
	o.RemainingQuantity = remaining

	return nil
}
