package config

import (
	"os"
)

// Config хранит настройки Gateway.
type Config struct {
	HTTPPort     string
	DataGRPCAddr string
}

// New читает настройки из переменных окружения и возвращает Config.
// Если переменная не задана — используется значение по умолчанию.
func New() (*Config, error) {
	port := getEnv("HTTP_PORT", "8080")
	addr := getEnv("DATA_GRPC_ADDR", "localhost:50052")

	return &Config{
		HTTPPort:     port,
		DataGRPCAddr: addr,
	}, nil
}

// getEnv возвращает значение переменной окружения.
// Если переменной нет или она пустая — возвращает def.
func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
