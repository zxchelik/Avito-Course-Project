package logger

import (
	"log/slog"
	"os"
)

// New создаёт и возвращает *slog.Logger в зависимости от env.
// env: "local" -> TextHandler debug, "dev" -> JSON debug, "prod" -> JSON info.
func New(env string) *slog.Logger {
	var l *slog.Logger

	switch env {
	case "local":
		l = slog.New(
			slog.NewTextHandler(
				os.Stdout,
				&slog.HandlerOptions{Level: slog.LevelDebug},
			),
		)
	case "dev":
		l = slog.New(
			slog.NewJSONHandler(
				os.Stdout,
				&slog.HandlerOptions{Level: slog.LevelDebug},
			),
		)
	case "prod":
		l = slog.New(
			slog.NewJSONHandler(
				os.Stdout,
				&slog.HandlerOptions{Level: slog.LevelInfo},
			),
		)
	default:
		// безопасный дефолт
		l = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	}

	return l
}
