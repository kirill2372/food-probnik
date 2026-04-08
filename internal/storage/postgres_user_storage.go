package storage

import (
	"context"

	"food-probnik/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ===============================
// Интерфейс (ВАЖНО)
// ===============================

type UserStorage interface {
	Create(user model.User) (model.User, error)
	GetByEmail(email string) (*model.User, error)
}

// ===============================
// Реализация Postgres
// ===============================

type PostgresUserStorage struct {
	pool *pgxpool.Pool
}

func NewPostgresUserStorage(pool *pgxpool.Pool) *PostgresUserStorage {
	return &PostgresUserStorage{pool: pool}
}

func (s *PostgresUserStorage) Create(user model.User) (model.User, error) {
	query := `
		INSERT INTO users (email, password_hash)
		VALUES ($1, $2)
		RETURNING id
	`

	err := s.pool.QueryRow(
		context.Background(),
		query,
		user.Email,
		user.PasswordHash,
	).Scan(&user.ID)

	if err != nil {
		return model.User{}, err
	}

	return user, nil
}

// ============================================================
// ИСПРАВЛЕНО: GetByEmail теперь обрабатывает случай "не найдено"
// ============================================================

func (s *PostgresUserStorage) GetByEmail(email string) (*model.User, error) {
	query := `
		SELECT id, email, password_hash
		FROM users
		WHERE email = $1
	`

	var user model.User

	err := s.pool.QueryRow(
		context.Background(),
		query,
		email,
	).Scan(&user.ID, &user.Email, &user.PasswordHash)

	if err != nil {
		// 👇 ГЛАВНОЕ: если пользователь не найден — возвращаем nil, nil
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &user, nil
}