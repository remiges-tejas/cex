package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

func Load() *Config {
	_ = godotenv.Load()

	cfg := &Config{
		App: AppConfig{
			Name:        getEnv("APP_NAME", "cex-go"),
			Environment: getEnv("APP_ENV", "development"),
			Version:     getEnv("APP_VERSION", "v0.0.1"),
		},

		Server: ServerConfig{
			Host: getEnv("SERVER_HOST", "0.0.0.0"),
			Port: getEnv("SERVER_PORT", "8080"),
		},

		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
			Name:     getEnv("DB_NAME", "cex"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},

		Kafka: KafkaConfig{
			Brokers: strings.Split(
				getEnv("KAFKA_BROKERS", "localhost:9092"),
				",",
			),
		},

		Redis: RedisConfig{
			Host: getEnv("REDIS_HOST", "localhost"),
			Port: getEnv("REDIS_PORT", "6379"),
		},
	}

	return cfg
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		log.Printf("%s not found. Using default: %s", key, fallback)
		return fallback
	}

	return value
}
