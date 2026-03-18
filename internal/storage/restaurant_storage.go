package storage

import "food-probnik/internal/model"

type RestaurantStorage interface {
	GetAll(limit, offset int, name, address, sort, order string) ([]model.Restaurant, int, error)
	GetByID(id int64) (*model.Restaurant, error)
	Create(r model.Restaurant) (model.Restaurant, error)
	Update(r model.Restaurant) (*model.Restaurant, error)
	Delete(id int64) error
}