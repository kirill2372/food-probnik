package model

// CartItem - один товар в корзине
type CartItem struct {
	ProductID int `json:"product_id"`
	Quantity  int `json:"quantity"`
}

// Cart - корзина пользователя
type Cart struct {
	UserID int        `json:"user_id"`
	Items  []CartItem `json:"items"`
}