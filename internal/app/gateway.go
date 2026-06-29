package app

import (
	"cex/internal/application/service"
	"cex/internal/config"
	"cex/internal/infrastructure/messaging/mock"
	"cex/internal/logger"
	"cex/internal/server"
	"cex/internal/transport/http/handler"
	"log/slog"
)

type Gateway struct {
	Config *config.Config
	Logger *slog.Logger
	Server *server.Server
}

func NewGateway() *Gateway {

	cfg := config.Load()

	log := logger.New(slog.LevelInfo)

	// Infrastructure
	publisher := mock.NewPublisher(log)

	// Application
	orderService := service.NewOrderService(publisher)

	// Transport
	orderHandler := handler.NewOrderHandler(orderService)

	httpServer := server.New(orderHandler)

	return &Gateway{
		Config: cfg,
		Logger: log,
		Server: httpServer,
	}
}
