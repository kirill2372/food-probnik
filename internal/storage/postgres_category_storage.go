package storage

import (
	"context"
	"food-probnik/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresCategoryStorage struct {
	db *pgxpool.Pool
}

func NewPostgresCategoryStorage(db *pgxpool.Pool) *PostgresCategoryStorage {
	return &PostgresCategoryStorage{db: db}
}

// Создать категорию
func (s *PostgresCategoryStorage) Create(c model.Category) (model.Category, error) {
	err := s.db.QueryRow(context.Background(),
		`INSERT INTO categories (restaurant_id, name, description)
		 VALUES ($1, $2, $3)
		 RETURNING id, created_at, updated_at`,
		c.RestaurantID, c.Name, c.Description,
	).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)

	if err != nil {
		return model.Category{}, err
	}

	return c, nil
}

// Получить по ID
func (s *PostgresCategoryStorage) GetByID(id int64) (*model.Category, error) {
	var c model.Category

	err := s.db.QueryRow(context.Background(),
		`SELECT id, restaurant_id, name, description, created_at, updated_at
		 FROM categories
		 WHERE id=$1`,
		id,
	).Scan(&c.ID, &c.RestaurantID, &c.Name, &c.Description, &c.CreatedAt, &c.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &c, nil
}

// Получить все категории ресторана
func (s *PostgresCategoryStorage) GetByRestaurant(restaurantID int64) ([]model.Category, error) {
	rows, err := s.db.Query(context.Background(),
		`SELECT id, restaurant_id, name, description, created_at, updated_at
		 FROM categories
		 WHERE restaurant_id=$1`,
		restaurantID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []model.Category

	for rows.Next() {
		var c model.Category
		if err := rows.Scan(&c.ID, &c.RestaurantID, &c.Name, &c.Description, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}

	return categories, nil
}

// Обновить категорию
func (s *PostgresCategoryStorage) Update(c model.Category) (*model.Category, error) {
	_, err := s.db.Exec(context.Background(),
		`UPDATE categories
		 SET name=$1, description=$2, updated_at=NOW()
		 WHERE id=$3`,
		c.Name, c.Description, c.ID,
	)
	if err != nil {
		return nil, err
	}

	return &c, nil
}

// Удалить категорию
func (s *PostgresCategoryStorage) Delete(id int64) error {
	_, err := s.db.Exec(context.Background(),
		`DELETE FROM categories WHERE id=$1`,
		id,
	)
	return err
}