package dto

// AddItemRequest - запрос на добавление товара
type AddItemRequest struct {
	ProductID int `json:"product_id" binding:"required"`
	Quantity  int `json:"quantity" binding:"required,min=1"`
}
// CartItemResponse - элемент корзины (расширенный)
type CartItemResponse struct {
	ProductID  int    `json:"product_id"`
	Name       string `json:"name"`
	Price      int    `json:"price"`
	Quantity   int    `json:"quantity"`
	TotalPrice int    `json:"total_price"`
}

// CartResponse - корзина
type CartResponse struct {
	Items      []CartItemResponse `json:"items"`
	TotalPrice int                `json:"total_price"`
}