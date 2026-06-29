package handler

import (
	"net/http"
	"time"

	"cex/internal/app/request"
	"cex/internal/application/command"
	"cex/internal/application/service"
	"cex/internal/domain/order"
	"cex/internal/transport/http/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type OrderHandler struct {
	orderService service.OrderService
}

func NewOrderHandler(
	orderService service.OrderService,
) *OrderHandler {

	return &OrderHandler{
		orderService: orderService,
	}
}

func (h *OrderHandler) PlaceOrder(c *gin.Context) {

	var req request.PlaceOrderRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, response.Response{
			Success: false,
			Message: err.Error(),
		})

		return
	}

	side, err := order.ParseSide(req.Side)
	if err != nil {

		c.JSON(http.StatusBadRequest, response.Response{
			Success: false,
			Message: err.Error(),
		})

		return
	}

	orderType, err := order.ParseOrderType(req.Type)
	if err != nil {

		c.JSON(http.StatusBadRequest, response.Response{
			Success: false,
			Message: err.Error(),
		})

		return
	}

	tif, err := order.ParseTimeInForce(req.TimeInForce)
	if err != nil {

		c.JSON(http.StatusBadRequest, response.Response{
			Success: false,
			Message: err.Error(),
		})

		return
	}

	price, err := decimal.NewFromString(req.LimitPrice)
	if err != nil {

		c.JSON(http.StatusBadRequest, response.Response{
			Success: false,
			Message: "invalid limit price",
		})

		return
	}

	qty, err := decimal.NewFromString(req.Quantity)
	if err != nil {

		c.JSON(http.StatusBadRequest, response.Response{
			Success: false,
			Message: "invalid quantity",
		})

		return
	}

	cmd := command.PlaceOrderCommand{

		RequestID: uuid.New(),

		ClientOrderID: req.ClientOrderID,

		UserID: uuid.New(), // Temporary until authentication exists.

		MarketID: req.MarketID,

		Side: side,

		OrderType: orderType,

		TimeInForce: tif,

		LimitPrice: price,

		Quantity: qty,

		ReceivedAt: time.Now().UTC(),
	}

	if err := h.orderService.PlaceOrder(
		c.Request.Context(),
		cmd,
	); err != nil {

		c.JSON(http.StatusInternalServerError, response.Response{
			Success: false,
			Message: err.Error(),
		})

		return
	}

	c.JSON(http.StatusAccepted, response.Response{
		Success: true,
		Message: "order accepted",
	})
}
