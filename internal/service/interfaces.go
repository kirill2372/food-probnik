package service

import "food-probnik/internal/model"

// UserServiceInterface — интерфейс для UserService
type UserServiceInterface interface {
	Register(email, password string) (model.User, error)
	Login(email, password string) (*model.User, error)
}