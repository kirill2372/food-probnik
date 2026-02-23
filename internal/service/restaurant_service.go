package service

import (
	"food-probnik/internal/model"
	"food-probnik/internal/storage"
)

// Сервис для работы с ресторанами
type RestaurantService struct {
	store storage.RestaurantStorage // любой storage, реализующий интерфейс
}

// Конструктор сервиса
func NewRestaurantService(store storage.RestaurantStorage) *RestaurantService {
	return &RestaurantService{store: store}
}

// Получить все рестораны
func (s *RestaurantService) GetAll() []model.Restaurant {
	return s.store.GetAll()
}

// Получить ресторан по ID
func (s *RestaurantService) GetByID(id int) (*model.Restaurant, bool) {
	return s.store.GetByID(id)
}

// Создать ресторан
func (s *RestaurantService) Create(name, address string) model.Restaurant {
	r := model.Restaurant{
		Name:    name,
		Address: address,
	}
	return s.store.Create(r)
}

// Обновить ресторан
func (s *RestaurantService) Update(id int, name, address string) (*model.Restaurant, bool) {
	r := model.Restaurant{
		ID:      id,
		Name:    name,
		Address: address,
	}
	return s.store.Update(r)
}

// Удалить ресторан
func (s *RestaurantService) Delete(id int) bool {
	return s.store.Delete(id)
}