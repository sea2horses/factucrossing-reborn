package internal

import (
	"log/slog"

	"github.com/dusted-go/logging/prettylog"
)

var logger *slog.Logger = slog.New(
	prettylog.NewHandler(
		&slog.HandlerOptions{
			Level: slog.LevelDebug,
		},
	),
)

func Logger() *slog.Logger {
	return logger
}
