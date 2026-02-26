package service

import (
	"errors"

	"food-probnik/internal/model"
	"food-probnik/internal/storage"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	storage storage.UserStorage
}

func NewUserService(storage storage.UserStorage) *UserService {
	return &UserService{storage: storage}
}

// ---------------------------
// Регистрация
// ---------------------------
func (s *UserService) Register(email, password string) (model.User, error) {
	// Хешируем пароль
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return model.User{}, err
	}

	user := model.User{
		Email:        email,
		PasswordHash: string(hash),
	}

	return s.storage.Create(user)
}

// ---------------------------
// Логин
// ---------------------------
func (s *UserService) Login(email, password string) (*model.User, error) {
	user, err := s.storage.GetByEmail(email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	// Проверяем пароль
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	return user, nil
}