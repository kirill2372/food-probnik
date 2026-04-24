package service

import (
	"encoding/json" // 👉 нужен чтобы превращать struct → JSON и обратно
	"errors"
	"time" // 👉 нужен для TTL (времени жизни кеша)

	"food-probnik/internal/model"
	"food-probnik/internal/storage"
)

var (
	ErrNotFound  = errors.New("restaurant not found")
	ErrForbidden = errors.New("action forbidden: user is not the owner")
)

// 👇 сервис теперь знает и про БД, и про кеш
type RestaurantService struct {
	storage storage.RestaurantStorage
	cache   *storage.CacheStorage // 👉 добавили Redis cache
}

// 👇 обновили конструктор — теперь передаём cache
func NewRestaurantService(storage storage.RestaurantStorage, cache *storage.CacheStorage) *RestaurantService {
	return &RestaurantService{
		storage: storage,
		cache:   cache,
	}
}

// -----------------------------
// GET ALL (с кешем)
// -----------------------------
func (s *RestaurantService) GetAll(
	limit int,
	offset int,
	name string,
	address string,
	sort string,
	order string,
) ([]model.Restaurant, int, error) {

	cacheKey := "restaurants:list" 
	// 👉 ключ в Redis (по нему ищем данные)

	// 1️⃣ ПРОБУЕМ ВЗЯТЬ ИЗ КЕША
	data, err := s.cache.Get(cacheKey)
	if err == nil {
		// 👉 если ошибки нет — значит данные есть в Redis

		var cached []model.Restaurant

		err = json.Unmarshal(data, &cached)
		// 👉 превращаем JSON обратно в Go структуру

		if err == nil {
			// 👉 если успешно распарсили — возвращаем кеш
			return cached, len(cached), nil
		}
	}

	// 2️⃣ ЕСЛИ КЕША НЕТ → ИДЁМ В БД
	restaurants, total, err := s.storage.GetAll(
		limit,
		offset,
		name,
		address,
		sort,
		order,
	)
	if err != nil {
		return nil, 0, err
	}

	// 3️⃣ СОХРАНЯЕМ В КЕШ
	jsonData, _ := json.Marshal(restaurants)
	// 👉 превращаем результат в JSON

	_ = s.cache.Set(cacheKey, jsonData, 30*time.Second)
	// 👉 кладём в Redis на 30 секунд

	return restaurants, total, nil
}

// -----------------------------
// GET BY ID (без кеша пока)
// -----------------------------
func (s *RestaurantService) GetByID(id int64) (*model.Restaurant, error) {
	r, err := s.storage.GetByID(id)
	if err != nil || r == nil {
		return nil, ErrNotFound
	}
	return r, nil
}

// -----------------------------
// CREATE + очистка кеша
// -----------------------------
func (s *RestaurantService) Create(name, address string, userID int64) (model.Restaurant, error) {

	r, err := s.storage.Create(model.Restaurant{
		Name:    name,
		Address: address,
		UserID:  userID,
	})

	if err == nil {
		_ = s.cache.Delete("restaurants:list")
		// 👉 УДАЛЯЕМ кеш, чтобы не было старых данных
	}

	return r, err
}

// -----------------------------
// UPDATE + очистка кеша
// -----------------------------
func (s *RestaurantService) Update(id int64, name, address string, userID int64) (*model.Restaurant, error) {

	r, err := s.storage.GetByID(id)
	if err != nil || r == nil {
		return nil, ErrNotFound
	}

	if r.UserID != userID {
		return nil, ErrForbidden
	}

	r.Name = name
	r.Address = address

	updated, err := s.storage.Update(*r)

	if err == nil {
		_ = s.cache.Delete("restaurants:list")
		// 👉 сбрасываем кеш после обновления
	}

	return updated, err
}

// -----------------------------
// DELETE + очистка кеша
// -----------------------------
func (s *RestaurantService) Delete(id, userID int64) error {

	r, err := s.storage.GetByID(id)
	if err != nil || r == nil {
		return ErrNotFound
	}

	if r.UserID != userID {
		return ErrForbidden
	}

	err = s.storage.Delete(id)

	if err == nil {
		_ = s.cache.Delete("restaurants:list")
		// 👉 сбрасываем кеш после удаления
	}

	return err
}