package storage

import "food-probnik/internal/model"

// Интерфейс для хранения ресторанов
type RestaurantStorage interface {
	GetAll() ([]model.Restaurant, error)               // Получить все рестораны
	GetByID(id int) (*model.Restaurant, error)         // Получить ресторан по ID, error = не найден
	Create(r model.Restaurant) (model.Restaurant, error) // Создать ресторан
	Update(r model.Restaurant) (*model.Restaurant, error) // Обновить ресторан
	Delete(id int) error // Удалить ресторан по ID
}

// Реализация интерфейса в памяти (InMemory)
type InMemoryRestaurantStorage struct {
	restaurants []model.Restaurant // slice для хранения ресторанов
}

// Конструктор InMemory
func NewInMemoryRestaurantStorage() *InMemoryRestaurantStorage {
	return &InMemoryRestaurantStorage{
		restaurants: []model.Restaurant{
			{ID: 1, Name: "Pizza Palace", Address: "Berlin, Alexanderplatz 1"},
			{ID: 2, Name: "Burger House", Address: "Berlin, Friedrichstrasse 10"},
			{ID: 3, Name: "Sushi World", Address: "Berlin, Potsdamer Platz 5"},
		},
	}
}

// Получить все рестораны
func (s *InMemoryRestaurantStorage) GetAll() []model.Restaurant {
	return s.restaurants
}

// Получить ресторан по ID
func (s *InMemoryRestaurantStorage) GetByID(id int) (*model.Restaurant, bool) {
	for i := range s.restaurants {
		if s.restaurants[i].ID == id {
			return &s.restaurants[i], true
		}
	}
	return nil, false
}

// Создать ресторан
func (s *InMemoryRestaurantStorage) Create(r model.Restaurant) model.Restaurant {
	// Генерация ID
	nextID := 1
	if len(s.restaurants) > 0 {
		nextID = s.restaurants[len(s.restaurants)-1].ID + 1
	}
	r.ID = nextID
	// Добавляем в slice
	s.restaurants = append(s.restaurants, r)
	return r
}

// Обновить ресторан
func (s *InMemoryRestaurantStorage) Update(r model.Restaurant) (*model.Restaurant, bool) {
	for i := range s.restaurants {
		if s.restaurants[i].ID == r.ID {
			s.restaurants[i].Name = r.Name
			s.restaurants[i].Address = r.Address
			return &s.restaurants[i], true
		}
	}
	return nil, false
}

// Удалить ресторан
func (s *InMemoryRestaurantStorage) Delete(id int) bool {
	for i := range s.restaurants {
		if s.restaurants[i].ID == id {
			s.restaurants = append(s.restaurants[:i], s.restaurants[i+1:]...)
			return true
		}
	}
	return false
}