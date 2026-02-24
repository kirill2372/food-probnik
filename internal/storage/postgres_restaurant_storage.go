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

// --------------------
// Получить все
// --------------------
func (s *PostgresRestaurantStorage) GetAll() []model.Restaurant {
	rows, err := s.db.Query(context.Background(),
		"SELECT id, name, address FROM restaurants")
	if err != nil {
		return []model.Restaurant{}
	}
	defer rows.Close()

	var restaurants []model.Restaurant

	for rows.Next() {
		var r model.Restaurant
		rows.Scan(&r.ID, &r.Name, &r.Address)
		restaurants = append(restaurants, r)
	}

	return restaurants
}

// --------------------
// Получить по ID
// --------------------
func (s *PostgresRestaurantStorage) GetByID(id int) (*model.Restaurant, bool) {
	var r model.Restaurant

	err := s.db.QueryRow(context.Background(),
		"SELECT id, name, address FROM restaurants WHERE id=$1",
		id,
	).Scan(&r.ID, &r.Name, &r.Address)

	if err != nil {
		return nil, false   // ✅ возвращаем nil
	}

	return &r, true   // ✅ возвращаем указатель
}

// --------------------
// Создать
// --------------------
func (s *PostgresRestaurantStorage) Create(r model.Restaurant) model.Restaurant {

	err := s.db.QueryRow(context.Background(),
		"INSERT INTO restaurants (name, address) VALUES ($1, $2) RETURNING id",
		r.Name, r.Address,
	).Scan(&r.ID)

	if err != nil {
		return model.Restaurant{}
	}

	return r
}

// --------------------
// Обновить
// --------------------
func (s *PostgresRestaurantStorage) Update(r model.Restaurant) (*model.Restaurant, bool) {

	cmdTag, err := s.db.Exec(context.Background(),
		"UPDATE restaurants SET name=$1, address=$2 WHERE id=$3",
		r.Name, r.Address, r.ID,
	)

	if err != nil || cmdTag.RowsAffected() == 0 {
		return nil, false
	}

	return &r, true
}

// --------------------
// Удалить
// --------------------
func (s *PostgresRestaurantStorage) Delete(id int) bool {

	cmdTag, err := s.db.Exec(context.Background(),
		"DELETE FROM restaurants WHERE id=$1",
		id,
	)

	if err != nil || cmdTag.RowsAffected() == 0 {
		return false
	}

	return true
}
