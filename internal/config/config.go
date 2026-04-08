package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config структура всех настроек приложения
type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	RedisAddr string

	JWTSecret string
}

// LoadConfig загружает .env с дефолтными значениями
func LoadConfig() *Config {

	// загружаем .env файл (если есть)
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️ .env file not found, using default values")
	}

	return &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "food_probnik"),

		RedisAddr: getEnv("REDIS_ADDR", "localhost:6379"),

		JWTSecret: getEnv("JWT_SECRET", "supersecretkey"),
	}
}

// getEnv возвращает переменную окружения или дефолтное значение
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}