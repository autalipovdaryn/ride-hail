package logger

import (
	"log/slog"
	"os"
)

const (
	local string = "local"
	dev   string = "dev"
	prod  string = "prod"
)

func SetupLogger(env string) *slog.Logger {
	var log *slog.Logger

	opts := &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			switch a.Key {
			case slog.TimeKey:
				a.Key = "timestamp"
			case slog.LevelKey:
				a.Key = "level"
			case slog.MessageKey:
				a.Key = "message"
			}
			return a
		},
	}

	switch env {
	case local:
		opts.Level = slog.LevelDebug
		log = slog.New(slog.NewTextHandler(os.Stdout, opts))
	case dev:
		opts.Level = slog.LevelDebug
		log = slog.New(slog.NewJSONHandler(os.Stdout, opts))
	case prod:
		opts.Level = slog.LevelInfo
		log = slog.New(slog.NewJSONHandler(os.Stdout, opts))
	}

	log.With(
		slog.String("service", "driver-service"),
		slog.String("hostname", "localhost"),
	)

	return log
}
