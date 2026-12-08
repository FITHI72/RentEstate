// Package logger настраивает структурированный JSON-логгер (log/slog),
// удобный для сбора логов в Kubernetes.
package logger

import (
	"log/slog"
	"os"
)

// New создаёт логгер с полем service, чтобы логи разных микросервисов
// можно было отфильтровать в общем хранилище.
func New(service string) *slog.Logger {
	h := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	l := slog.New(h).With("service", service)
	slog.SetDefault(l)
	return l
}
