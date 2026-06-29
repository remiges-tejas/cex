package logger

import (
	"log/slog"
	"os"
)

func New(level slog.Level) *slog.Logger {

	opts := &slog.HandlerOptions{
		Level: level,
	}
	handler := slog.NewJSONHandler(os.Stdout, opts)
	return slog.New(handler)

}
