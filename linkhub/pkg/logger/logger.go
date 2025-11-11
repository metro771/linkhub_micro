package logger

import (
	"log/slog"
	"os"
)

func New(appEnv string) *slog.Logger {
	var handler slog.Handler

	if appEnv == "dev" {
		handler = slog.NewTextHandler(os.Stdout, nil)
	} else {
		handler = slog.NewJSONHandler(os.Stdout, nil)
	}
	return slog.New(handler)
}
