package main

import (
	"cex/internal/app"
	"log/slog"
)

func main() {

	gateway := app.NewGateway()

	gateway.Logger.Info(
		"Starting CEX Gateway",
		slog.String("environment", gateway.Config.App.Environment),
		slog.String("version", gateway.Config.App.Version),
	)

	err := gateway.Server.Run(":" + gateway.Config.Server.Port)

	if err != nil {

		gateway.Logger.Error(
			"failed to start server",
			slog.String("error", err.Error()),
		)

	}
}
