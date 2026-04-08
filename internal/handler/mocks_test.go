package handler

import (
	"food-probnik/internal/model"
)

// MockUserService — мок для service.UserService
type MockUserService struct {
	RegisterFunc func(email, password string) (model.User, error)
	LoginFunc    func(email, password string) (*model.User, error)
}

func (m *MockUserService) Register(email, password string) (model.User, error) {
	return m.RegisterFunc(email, password)
}

func (m *MockUserService) Login(email, password string) (*model.User, error) {
	return m.LoginFunc(email, password)
}