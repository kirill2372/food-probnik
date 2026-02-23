package main

import (
	"food-probnik/internal/handler"
	"food-probnik/internal/service"
	"food-probnik/internal/storage"
)

func main() {
	// 1️⃣ Создаём слой хранения (in-memory)
	store := storage.NewInMemoryRestaurantStorage()

	// 2️⃣ Создаём сервис и передаём storage
	svc := service.NewRestaurantService(store)

	// 3️⃣ Создаём handler и передаём сервис
	h := handler.NewRestaurantHandler(svc)

	// 4️⃣ Создаём router и регистрируем handler
	r := handler.SetupRouter(h)

	// 5️⃣ Запускаем сервер
	r.Run(":8080")
}