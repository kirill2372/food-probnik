package dto

// CreateProductRequest - создание товара
type CreateProductRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Price       int    `json:"price" binding:"required,min=1"`
	CategoryID  int    `json:"category_id" binding:"required"`
}