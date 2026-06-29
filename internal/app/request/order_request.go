package request

type PlaceOrderRequest struct {
	ClientOrderID *string `json:"client_order_id"`

	MarketID string `json:"market_id"`

	Side string `json:"side"`

	Type string `json:"type"`

	TimeInForce string `json:"time_in_force"`

	LimitPrice string `json:"limit_price"`

	Quantity string `json:"quantity"`
}
