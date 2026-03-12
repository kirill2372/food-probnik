package service

import (
	"errors"
	"food-probnik/internal/model"
	"food-probnik/internal/storage"
)

type CategoryService struct {
	categoryStorage   storage.CategoryStorage
	restaurantStorage storage.RestaurantStorage
}

func NewCategoryService(
	categoryStorage storage.CategoryStorage,
	restaurantStorage storage.RestaurantStorage,
) *CategoryService {
	return &CategoryService{
		categoryStorage:   categoryStorage,
		restaurantStorage: restaurantStorage,
	}
}

// Создание категории
func (s *CategoryService) CreateCategory(c model.Category, userID int64) (model.Category, error) {
	restaurant, err := s.restaurantStorage.GetByID(c.RestaurantID)
	if err != nil {
		return model.Category{}, err
	}

	if restaurant.UserID != userID {
		return model.Category{}, errors.New("forbidden")
	}

	return s.categoryStorage.Create(c)
}

// Получить категории ресторана
func (s *CategoryService) GetByRestaurant(restaurantID int64, userID int64) ([]model.Category, error) {
	restaurant, err := s.restaurantStorage.GetByID(restaurantID)
	if err != nil {
		return nil, err
	}

	if restaurant.UserID != userID {
		return nil, errors.New("forbidden")
	}

	return s.categoryStorage.GetByRestaurant(restaurantID)
}

// Обновить категорию
func (s *CategoryService) UpdateCategory(c model.Category, userID int64) (*model.Category, error) {
	existingCategory, err := s.categoryStorage.GetByID(c.ID)
	if err != nil {
		return nil, err
	}

	restaurant, err := s.restaurantStorage.GetByID(existingCategory.RestaurantID)
	if err != nil {
		return nil, err
	}

	if restaurant.UserID != userID {
		return nil, errors.New("forbidden")
	}

	return s.categoryStorage.Update(c)
}

// Удалить категорию
func (s *CategoryService) DeleteCategory(categoryID int64, userID int64) error {
	existingCategory, err := s.categoryStorage.GetByID(categoryID)
	if err != nil {
		return err
	}

	restaurant, err := s.restaurantStorage.GetByID(existingCategory.RestaurantID)
	if err != nil {
		return err
	}

	if restaurant.UserID != userID {
		return errors.New("forbidden")
	}

	return s.categoryStorage.Delete(categoryID)
}