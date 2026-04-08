package storage

import (
	"log"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	// Инициализируем тестовую БД
	err := InitTestDB()
	if err != nil {
		log.Printf("Warning: could not init test DB: %v", err)
		log.Printf("Make sure test database 'food_probnik_test' exists")
		log.Printf("Run: createdb food_probnik_test")
	}

	// Запускаем тесты
	code := m.Run()

	// Выходим
	os.Exit(code)
}