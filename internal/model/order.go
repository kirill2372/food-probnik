package model

import "time"

// Order - заказ
type Order struct {
	ID         int       `json:"id"`
	UserID     int       `json:"user_id"`
	TotalPrice int       `json:"total_price"`
	Status     string    `json:"status"` // 👈 добавили
	CreatedAt  time.Time `json:"created_at"`
}

// OrderItem - позиция заказа
type OrderItem struct {
	ID        int `json:"id"`
	OrderID   int `json:"order_id"`
	ProductID int `json:"product_id"`
	Quantity  int `json:"quantity"`
	Price     int `json:"price"`
}