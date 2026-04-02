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

// LoadConfig загружает .env
func LoadConfig() *Config {

	// загружаем .env файл
	err := godotenv.Load()
	if err != nil {
		log.Println("⚠️ .env file not found")
	}

	return &Config{
		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),

		RedisAddr: os.Getenv("REDIS_ADDR"),

		JWTSecret: os.Getenv("JWT_SECRET"),
	}
}