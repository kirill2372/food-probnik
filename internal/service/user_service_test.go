package service

import (
	"errors"
	"testing"

	"food-probnik/internal/model"

	"golang.org/x/crypto/bcrypt"
)

// ============================================================
// MOCK для UserStorage
// ============================================================

type MockUserRepository struct {
	CreateFunc     func(user model.User) (model.User, error)
	GetByEmailFunc func(email string) (*model.User, error)
}

func (m *MockUserRepository) Create(user model.User) (model.User, error) {
	if m.CreateFunc == nil {
		return model.User{}, nil
	}
	return m.CreateFunc(user)
}

func (m *MockUserRepository) GetByEmail(email string) (*model.User, error) {
	if m.GetByEmailFunc == nil {
		return nil, nil
	}
	return m.GetByEmailFunc(email)
}

// ============================================================
// ВСПОМОГАТЕЛЬНАЯ ФУНКЦИЯ: генерация реального хеша для тестов
// ============================================================

func hashPassword(password string) string {
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash)
}

// ============================================================
// ТЕСТ 1: Успешная регистрация
// ============================================================

func TestUserService_Register_Success(t *testing.T) {
	mockRepo := &MockUserRepository{
		GetByEmailFunc: func(email string) (*model.User, error) {
			return nil, nil
		},
		CreateFunc: func(user model.User) (model.User, error) {
			user.ID = 1
			return user, nil
		},
	}

	service := NewUserService(mockRepo)

	user, err := service.Register("test@test.com", "123456")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if user.Email != "test@test.com" {
		t.Fatalf("expected email test@test.com, got %s", user.Email)
	}

	if user.ID != 1 {
		t.Fatalf("expected ID 1, got %d", user.ID)
	}
}

// ============================================================
// ТЕСТ 2: Ошибка при создании пользователя (проблема с БД)
// ============================================================

func TestUserService_Register_DBError(t *testing.T) {
	mockRepo := &MockUserRepository{
		GetByEmailFunc: func(email string) (*model.User, error) {
			return nil, nil
		},
		CreateFunc: func(user model.User) (model.User, error) {
			return model.User{}, errors.New("database connection error")
		},
	}

	service := NewUserService(mockRepo)

	_, err := service.Register("test@test.com", "123456")

	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

// ============================================================
// ТЕСТ 3: Попытка зарегистрировать существующего пользователя
// ============================================================

func TestUserService_Register_UserAlreadyExists(t *testing.T) {
	existingUser := &model.User{ID: 1, Email: "test@test.com"}

	mockRepo := &MockUserRepository{
		GetByEmailFunc: func(email string) (*model.User, error) {
			return existingUser, nil
		},
		CreateFunc: func(user model.User) (model.User, error) {
			t.Fatal("Create should not be called when user already exists")
			return model.User{}, nil
		},
	}

	service := NewUserService(mockRepo)

	_, err := service.Register("test@test.com", "123456")

	if err == nil {
		t.Fatalf("expected error (user already exists), got nil")
	}

	if err.Error() != "user already exists" {
		t.Fatalf("expected 'user already exists', got '%s'", err.Error())
	}
}

// ============================================================
// ТЕСТ 4: Успешный логин
// ============================================================

func TestUserService_Login_Success(t *testing.T) {
	// 👇 Генерируем РЕАЛЬНЫЙ хеш для пароля "123456"
	hashedPassword := hashPassword("123456")

	mockRepo := &MockUserRepository{
		GetByEmailFunc: func(email string) (*model.User, error) {
			return &model.User{
				ID:           1,
				Email:        "test@test.com",
				PasswordHash: hashedPassword,
			}, nil
		},
	}

	service := NewUserService(mockRepo)

	user, err := service.Login("test@test.com", "123456")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if user.Email != "test@test.com" {
		t.Fatalf("expected email test@test.com, got %s", user.Email)
	}
}

// ============================================================
// ТЕСТ 5: Логин с неверным паролем
// ============================================================

func TestUserService_Login_WrongPassword(t *testing.T) {
	hashedPassword := hashPassword("123456")

	mockRepo := &MockUserRepository{
		GetByEmailFunc: func(email string) (*model.User, error) {
			return &model.User{
				ID:           1,
				Email:        "test@test.com",
				PasswordHash: hashedPassword,
			}, nil
		},
	}

	service := NewUserService(mockRepo)

	_, err := service.Login("test@test.com", "wrongpassword")

	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if err.Error() != "invalid email or password" {
		t.Fatalf("expected 'invalid email or password', got '%s'", err.Error())
	}
}

// ============================================================
// ТЕСТ 6: Логин с несуществующим email
// ============================================================

func TestUserService_Login_UserNotFound(t *testing.T) {
	mockRepo := &MockUserRepository{
		GetByEmailFunc: func(email string) (*model.User, error) {
			// 👇 Пользователь не найден (nil, nil)
			return nil, nil
		},
	}

	service := NewUserService(mockRepo)

	_, err := service.Login("nonexistent@test.com", "123456")

	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if err.Error() != "invalid email or password" {
		t.Fatalf("expected 'invalid email or password', got '%s'", err.Error())
	}
}