package storage

import (
	"context"
	"food-probnik/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRestaurantStorage struct {
	db *pgxpool.Pool
}

func NewPostgresRestaurantStorage(db *pgxpool.Pool) *PostgresRestaurantStorage {
	return &PostgresRestaurantStorage{db: db}
}

// Получить все рестораны
func (s *PostgresRestaurantStorage) GetAll(limit, offset int) ([]model.Restaurant, int, error) {

	// 1. Получаем данные
	rows, err := s.db.Query(context.Background(),
		`SELECT id, name, address, user_id
		 FROM restaurants
		 LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var restaurants []model.Restaurant

	for rows.Next() {
		var r model.Restaurant
		err := rows.Scan(&r.ID, &r.Name, &r.Address, &r.UserID)
		if err != nil {
			return nil, 0, err
		}
		restaurants = append(restaurants, r)
	}

	// 2. Считаем total
	var total int
	err = s.db.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM restaurants`,
	).Scan(&total)

	if err != nil {
		return nil, 0, err
	}

	return restaurants, total, nil
}

func (s *PostgresRestaurantStorage) GetByID(id int64) (*model.Restaurant, error) {

	row := s.db.QueryRow(
		context.Background(),
		`SELECT id, name, address, user_id
		 FROM restaurants
		 WHERE id=$1`,
		id,
	)

	var r model.Restaurant

	err := row.Scan(&r.ID, &r.Name, &r.Address, &r.UserID)
	if err != nil {
		return nil, err
	}

	return &r, nil
}

func (s *PostgresRestaurantStorage) Create(r model.Restaurant) (model.Restaurant, error) {
	err := s.db.QueryRow(context.Background(),
		"INSERT INTO restaurants (name, address, user_id) VALUES ($1, $2, $3) RETURNING id",
		r.Name, r.Address, r.UserID,
	).Scan(&r.ID)
	if err != nil {
		return model.Restaurant{}, err
	}
	return r, nil
}

func (s *PostgresRestaurantStorage) Update(r model.Restaurant) (*model.Restaurant, error) {
	_, err := s.db.Exec(context.Background(),
		"UPDATE restaurants SET name=$1, address=$2 WHERE id=$3",
		r.Name, r.Address, r.ID,
	)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *PostgresRestaurantStorage) Delete(id int64) error {
	_, err := s.db.Exec(context.Background(), "DELETE FROM restaurants WHERE id=$1", id)
	return err
}