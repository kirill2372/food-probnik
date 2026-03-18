package service

import (
	"errors"
	"food-probnik/internal/model"
	"food-probnik/internal/storage"
)

var (
	ErrNotFound  = errors.New("restaurant not found")
	ErrForbidden = errors.New("action forbidden: user is not the owner")
)

type RestaurantService struct {
	storage storage.RestaurantStorage
}

func NewRestaurantService(storage storage.RestaurantStorage) *RestaurantService {
	return &RestaurantService{storage: storage}
}

func (s *RestaurantService) GetAll(
	limit int,
	offset int,
	name string,
	address string,
	sort string,
	order string,
) ([]model.Restaurant, int, error) {

	return s.storage.GetAll(limit, offset, name, address, sort, order)
}

func (s *RestaurantService) GetByID(id int64) (*model.Restaurant, error) {
	r, err := s.storage.GetByID(id)
	if err != nil || r == nil {
		return nil, ErrNotFound
	}
	return r, nil
}

func (s *RestaurantService) Create(name, address string, userID int64) (model.Restaurant, error) {
	return s.storage.Create(model.Restaurant{
		Name:   name,
		Address: address,
		UserID: userID,
	})
}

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
	return s.storage.Update(*r)
}

func (s *RestaurantService) Delete(id, userID int64) error {
	r, err := s.storage.GetByID(id)
	if err != nil || r == nil {
		return ErrNotFound
	}

	if r.UserID != userID {
		return ErrForbidden
	}

	return s.storage.Delete(id)
}