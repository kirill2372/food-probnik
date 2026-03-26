package service

import (
	"context"

	"food-probnik/internal/model"
	"food-probnik/internal/storage"
)

// ProductService - бизнес логика
type ProductService struct {
	storage *storage.ProductStorage
}

// NewProductService - конструктор
func NewProductService(storage *storage.ProductStorage) *ProductService {
	return &ProductService{storage: storage}
}

// Create - создать продукт
func (s *ProductService) Create(ctx context.Context, product model.Product) (int, error) {
	return s.storage.Create(ctx, product)
}

// GetByID - нужен для корзины
func (s *ProductService) GetByID(ctx context.Context, id int) (*model.Product, error) {
	return s.storage.GetByID(ctx, id)
}

// GetByCategory - список товаров
func (s *ProductService) GetByCategory(ctx context.Context, categoryID int) ([]model.Product, error) {
	return s.storage.GetByCategory(ctx, categoryID)
}