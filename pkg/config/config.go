// Package config читает настройки сервисов из переменных окружения
// (12-factor: одна и та же сборка работает в docker-compose и Kubernetes).
package config

import (
	"os"
	"strconv"
	"time"
)

// String возвращает значение переменной окружения или значение по умолчанию.
func String(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

// Int — целочисленная настройка.
func Int(key string, def int) int {
	if v, ok := os.LookupEnv(key); ok {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

// Duration — настройка-длительность в формате Go ("15s", "24h").
func Duration(key string, def time.Duration) time.Duration {
	if v, ok := os.LookupEnv(key); ok {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

// Bool — логическая настройка ("true"/"1").
func Bool(key string, def bool) bool {
	if v, ok := os.LookupEnv(key); ok {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return def
}
