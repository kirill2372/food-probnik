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

	// 👉 1. Проверяем, есть ли уже пользователь
	existingUser, _ := s.storage.GetByEmail(email)
	if existingUser != nil {
		return model.User{}, errors.New("user already exists")
	}

	// 👉 2. Хешируем пароль (безопасность)
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return model.User{}, err
	}

	// 👉 3. Создаём пользователя
	user := model.User{
		Email:        email,
		PasswordHash: string(hash),
		Role:         "user", // 🔥 ВОТ ЭТО МЫ ДОБАВИЛИ
	}

	// 👉 4. Сохраняем в БД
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

	// 👇 ВАЖНО: проверяем, найден ли пользователь
	if user == nil {
		return nil, errors.New("invalid email or password")
	}

	// Проверяем пароль
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	return user, nil
}