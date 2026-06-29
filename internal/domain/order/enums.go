package order

import (
	"encoding/json"
	"fmt"
	"strings"
)

//
// ==============================
// Side
// ==============================
//

type Side uint8

const (
	SideUnknown Side = iota
	SideBuy
	SideSell
)

func (s Side) String() string {
	switch s {
	case SideBuy:
		return "BUY"
	case SideSell:
		return "SELL"
	default:
		return "UNKNOWN"
	}
}

func ParseSide(value string) (Side, error) {
	switch strings.ToUpper(value) {
	case "BUY":
		return SideBuy, nil
	case "SELL":
		return SideSell, nil
	default:
		return SideUnknown, fmt.Errorf("invalid side: %s", value)
	}
}

func (s Side) IsValid() bool {
	return s == SideBuy || s == SideSell
}

func (s Side) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

func (s *Side) UnmarshalJSON(data []byte) error {

	var value string

	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}

	side, err := ParseSide(value)
	if err != nil {
		return err
	}

	*s = side

	return nil
}

//
// ==============================
// Order Type
// ==============================
//

type OrderType uint8

const (
	TypeUnknown OrderType = iota
	OrderTypeLimit
	OrderTypeMarket
	OrderTypeStop
	OrderTypeStopLimit
)

func (t OrderType) String() string {

	switch t {

	case OrderTypeLimit:
		return "LIMIT"

	case OrderTypeMarket:
		return "MARKET"

	case OrderTypeStop:
		return "STOP"

	case OrderTypeStopLimit:
		return "STOP_LIMIT"

	default:
		return "UNKNOWN"

	}

}

func (t OrderType) IsValid() bool {
	switch t {
	case OrderTypeLimit,
		OrderTypeMarket,
		OrderTypeStop,
		OrderTypeStopLimit:
		return true
	default:
		return false
	}
}
func ParseOrderType(value string) (OrderType, error) {

	switch strings.ToUpper(value) {

	case "LIMIT":
		return OrderTypeLimit, nil

	case "MARKET":
		return OrderTypeMarket, nil

	case "STOP":
		return OrderTypeStop, nil

	case "STOP_LIMIT":
		return OrderTypeStopLimit, nil

	default:
		return TypeUnknown, fmt.Errorf("invalid order type: %s", value)

	}

}

//
// ==============================
// Time In Force
// ==============================
//

type TimeInForce uint8

const (
	TimeInForceUnknown TimeInForce = iota
	TimeInForceGTC
	TimeInForceIOC
	TimeInForceFOK
)

func (t TimeInForce) String() string {

	switch t {

	case TimeInForceGTC:
		return "GTC"

	case TimeInForceIOC:
		return "IOC"

	case TimeInForceFOK:
		return "FOK"

	default:
		return "UNKNOWN"

	}

}

func (t TimeInForce) IsValid() bool {
	switch t {
	case TimeInForceGTC,
		TimeInForceIOC,
		TimeInForceFOK:
		return true
	default:
		return false
	}
}
func ParseTimeInForce(value string) (TimeInForce, error) {

	switch strings.ToUpper(value) {

	case "GTC":
		return TimeInForceGTC, nil

	case "IOC":
		return TimeInForceIOC, nil

	case "FOK":
		return TimeInForceFOK, nil

	default:
		return TimeInForceUnknown, fmt.Errorf("invalid time in force: %s", value)

	}

}

//
// ==============================
// Order Status
// ==============================
//

type OrderStatus uint8

const (
	OrderStatusUnknown OrderStatus = iota
	OrderStatusPending
	OrderStatusOpen
	OrderStatusPartiallyFilled
	OrderStatusFilled
	OrderStatusCancelled
	OrderStatusRejected
)

func (s OrderStatus) String() string {

	switch s {

	case OrderStatusPending:
		return "PENDING"

	case OrderStatusOpen:
		return "OPEN"

	case OrderStatusPartiallyFilled:
		return "PARTIALLY_FILLED"

	case OrderStatusFilled:
		return "FILLED"

	case OrderStatusCancelled:
		return "CANCELLED"

	case OrderStatusRejected:
		return "REJECTED"

	default:
		return "UNKNOWN"

	}

}

func (s OrderStatus) IsValid() bool {
	switch s {
	case OrderStatusPending,
		OrderStatusOpen,
		OrderStatusPartiallyFilled,
		OrderStatusFilled,
		OrderStatusCancelled,
		OrderStatusRejected:
		return true
	default:
		return false
	}
}
