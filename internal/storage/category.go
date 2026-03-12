package storage

import "food-probnik/internal/model"

type CategoryStorage interface {
	Create(c model.Category) (model.Category, error)
	GetByID(id int64) (*model.Category, error)
	GetByRestaurant(restaurantID int64) ([]model.Category, error)
	Update(c model.Category) (*model.Category, error)
	Delete(id int64) error
}