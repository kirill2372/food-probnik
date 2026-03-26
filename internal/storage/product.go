package storage

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"food-probnik/internal/model"
)

// ProductStorage - работа с продуктами
type ProductStorage struct {
	db *pgxpool.Pool // 👈 ВАЖНО: используем твой реальный тип
}

// NewProductStorage - конструктор
func NewProductStorage(db *pgxpool.Pool) *ProductStorage {
	return &ProductStorage{db: db}
}

// Create - создать продукт
func (s *ProductStorage) Create(ctx context.Context, product model.Product) (int, error) {
	query := `
		INSERT INTO products (name, description, price, category_id)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	var id int

	err := s.db.QueryRow(ctx, query,
		product.Name,
		product.Description,
		product.Price,
		product.CategoryID,
	).Scan(&id)

	return id, err
}

// GetByID - получить продукт (важно для корзины)
func (s *ProductStorage) GetByID(ctx context.Context, id int) (*model.Product, error) {
	query := `
		SELECT id, name, description, price, category_id, created_at
		FROM products
		WHERE id = $1
	`

	var p model.Product

	err := s.db.QueryRow(ctx, query, id).Scan(
		&p.ID,
		&p.Name,
		&p.Description,
		&p.Price,
		&p.CategoryID,
		&p.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &p, nil
}

// GetByCategory - список товаров категории
func (s *ProductStorage) GetByCategory(ctx context.Context, categoryID int) ([]model.Product, error) {
	query := `
		SELECT id, name, description, price, category_id, created_at
		FROM products
		WHERE category_id = $1
	`

	rows, err := s.db.Query(ctx, query, categoryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []model.Product

	for rows.Next() {
		var p model.Product

		if err := rows.Scan(
			&p.ID,
			&p.Name,
			&p.Description,
			&p.Price,
			&p.CategoryID,
			&p.CreatedAt,
		); err != nil {
			return nil, err
		}

		products = append(products, p)
	}

	return products, nil
}