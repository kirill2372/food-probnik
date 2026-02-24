package main

import (
	"log"

	"food-probnik/internal/handler"
	"food-probnik/internal/service"
	"food-probnik/internal/storage"
)

func main() {

	// 1️⃣ Подключаемся к PostgreSQL
	pool, err := storage.NewPostgresPool()
	if err != nil {
		log.Fatal(err)
	}

	// 2️⃣ Используем PostgresStorage
	store := storage.NewPostgresRestaurantStorage(pool)

	// 3️⃣ Передаём в сервис
	svc := service.NewRestaurantService(store)

	// 4️⃣ Передаём в handler
	h := handler.NewRestaurantHandler(svc)

	// 5️⃣ Настраиваем роутер
	r := handler.SetupRouter(h)

	r.Run(":8080")
}