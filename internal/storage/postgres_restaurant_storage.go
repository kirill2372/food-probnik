package storage

import (
	"context"
	"food-probnik/internal/model"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRestaurantStorage struct {
	db *pgxpool.Pool
}

func NewPostgresRestaurantStorage(db *pgxpool.Pool) *PostgresRestaurantStorage {
	return &PostgresRestaurantStorage{db: db}
}

// Получить все рестораны
func (s *PostgresRestaurantStorage) GetAll(
	limit, offset int,
	name, address, sort, order string,
) ([]model.Restaurant, int, error) {

	query := `
		SELECT id, name, address, user_id
		FROM restaurants
		WHERE 1=1
	`

	args := []interface{}{}
	argID := 1

	// 🔍 фильтр по имени
	if name != "" {
		query += " AND name ILIKE $" + strconv.Itoa(argID)
		args = append(args, "%"+name+"%")
		argID++
	}

	// 🔍 фильтр по адресу
	if address != "" {
		query += " AND address ILIKE $" + strconv.Itoa(argID)
		args = append(args, "%"+address+"%")
		argID++
	}

	// 🔽 СОРТИРОВКА (безопасная!)
	allowedSortFields := map[string]string{
		"id":      "id",
		"name":    "name",
		"address": "address",
	}

	sortField, ok := allowedSortFields[sort]
	if !ok {
		sortField = "id"
	}

	orderUpper := strings.ToUpper(order)
	if orderUpper != "ASC" && orderUpper != "DESC" {
		orderUpper = "ASC"
	}

	query += " ORDER BY " + sortField + " " + orderUpper

	// 📄 pagination
	query += " LIMIT $" + strconv.Itoa(argID)
	args = append(args, limit)
	argID++

	query += " OFFSET $" + strconv.Itoa(argID)
	args = append(args, offset)

	rows, err := s.db.Query(context.Background(), query, args...)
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

	// 🔢 COUNT (с теми же фильтрами)
	countQuery := `
		SELECT COUNT(*) FROM restaurants WHERE 1=1
	`

	countArgs := []interface{}{}
	argID = 1

	if name != "" {
		countQuery += " AND name ILIKE $" + strconv.Itoa(argID)
		countArgs = append(countArgs, "%"+name+"%")
		argID++
	}

	if address != "" {
		countQuery += " AND address ILIKE $" + strconv.Itoa(argID)
		countArgs = append(countArgs, "%"+address+"%")
	}

	var total int
	err = s.db.QueryRow(context.Background(), countQuery, countArgs...).Scan(&total)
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