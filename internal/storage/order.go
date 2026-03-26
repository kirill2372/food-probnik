package storage

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"food-probnik/internal/model"
)

// OrderStorage
type OrderStorage struct {
	db *pgxpool.Pool
}

// NewOrderStorage
func NewOrderStorage(db *pgxpool.Pool) *OrderStorage {
	return &OrderStorage{db: db}
}

// CreateOrder - создаём заказ + items в транзакции
func (s *OrderStorage) CreateOrder(ctx context.Context, order model.Order, items []model.OrderItem) (int, error) {

	// начинаем транзакцию
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	// -----------------------------
	// 1. создаём заказ
	// -----------------------------

	var orderID int

	err = tx.QueryRow(ctx, `
		INSERT INTO orders (user_id, total_price)
		VALUES ($1, $2)
		RETURNING id
	`, order.UserID, order.TotalPrice).Scan(&orderID)

	if err != nil {
		return 0, err
	}

	// -----------------------------
	// 2. создаём order_items
	// -----------------------------

	for _, item := range items {
		_, err := tx.Exec(ctx, `
			INSERT INTO order_items (order_id, product_id, quantity, price)
			VALUES ($1, $2, $3, $4)
		`, orderID, item.ProductID, item.Quantity, item.Price)

		if err != nil {
			return 0, err
		}
	}

	// -----------------------------
	// 3. коммит
	// -----------------------------

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}

	return orderID, nil
}
// GetOrdersByUser - список заказов пользователя
func (s *OrderStorage) GetOrdersByUser(ctx context.Context, userID int) ([]model.Order, error) {
	query := `
		SELECT id, user_id, total_price, status, created_at
		FROM orders
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := s.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []model.Order

	for rows.Next() {
		var o model.Order

		if err := rows.Scan(
			&o.ID,
			&o.UserID,
			&o.TotalPrice,
			&o.Status,
			&o.CreatedAt,
		); err != nil {
			return nil, err
		}

		orders = append(orders, o)
	}

	return orders, nil
}
// GetOrderItems - позиции заказа
func (s *OrderStorage) GetOrderItems(ctx context.Context, orderID int) ([]model.OrderItem, error) {
	query := `
		SELECT id, order_id, product_id, quantity, price
		FROM order_items
		WHERE order_id = $1
	`

	rows, err := s.db.Query(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []model.OrderItem

	for rows.Next() {
		var i model.OrderItem

		if err := rows.Scan(
			&i.ID,
			&i.OrderID,
			&i.ProductID,
			&i.Quantity,
			&i.Price,
		); err != nil {
			return nil, err
		}

		items = append(items, i)
	}

	return items, nil
}
// GetOrderByID - получить заказ по id и user_id
func (s *OrderStorage) GetOrderByID(ctx context.Context, orderID int, userID int) (*model.Order, error) {
	query := `
		SELECT id, user_id, total_price, status, created_at
		FROM orders
		WHERE id = $1 AND user_id = $2
	`

	var o model.Order

	err := s.db.QueryRow(ctx, query, orderID, userID).Scan(
		&o.ID,
		&o.UserID,
		&o.TotalPrice,
		&o.Status,
		&o.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &o, nil
}
// UpdateStatus - обновить статус заказа
func (s *OrderStorage) UpdateStatus(ctx context.Context, orderID int, status string) error {
	query := `
		UPDATE orders
		SET status = $1
		WHERE id = $2
	`

	_, err := s.db.Exec(ctx, query, status, orderID)
	return err
}