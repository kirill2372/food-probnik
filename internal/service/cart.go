package service

import (
	"context"
	"errors"

	"food-probnik/internal/model"
	"food-probnik/internal/storage"
	"food-probnik/internal/dto"
)

// CartService - бизнес логика корзины
type CartService struct {
	storage        *storage.CartStorage
	productService *ProductService // 👈 добавили
}

// NewCartService - конструктор
func NewCartService(
	storage *storage.CartStorage,
	productService *ProductService, // 👈 добавили
) *CartService {
	return &CartService{
		storage:        storage,
		productService: productService,
	}
}

// AddItem - добавить товар в корзину
func (s *CartService) AddItem(ctx context.Context, userID int, item model.CartItem) error {

	// -----------------------------
	// 🔥 1. Проверяем продукт в БД
	// -----------------------------

	product, err := s.productService.GetByID(ctx, item.ProductID)
	if err != nil || product == nil {
		return errors.New("product not found")
	}

	// -----------------------------
	// 2. Получаем корзину
	// -----------------------------

	cart, err := s.storage.GetCart(ctx, userID)
	if err != nil {
		return err
	}

	// -----------------------------
	// 3. Если товар уже есть → увеличиваем количество
	// -----------------------------

	for i, it := range cart.Items {
		if it.ProductID == item.ProductID {
			cart.Items[i].Quantity += item.Quantity
			return s.storage.SaveCart(ctx, *cart)
		}
	}

	// -----------------------------
	// 4. Иначе добавляем новый
	// -----------------------------

	cart.Items = append(cart.Items, item)

	return s.storage.SaveCart(ctx, *cart)
}

// GetCart - получить корзину
func (s *CartService) GetCart(ctx context.Context, userID int) (*dto.CartResponse, error) {

	// получаем корзину из Redis
	cart, err := s.storage.GetCart(ctx, userID)
	if err != nil {
		return nil, err
	}

	var response dto.CartResponse

	// проходимся по товарам
	for _, item := range cart.Items {

		// получаем продукт из БД
		product, err := s.productService.GetByID(ctx, item.ProductID)
		if err != nil {
			continue // если продукт удалён — просто пропускаем
		}

		total := product.Price * item.Quantity

		response.Items = append(response.Items, dto.CartItemResponse{
			ProductID:  product.ID,
			Name:       product.Name,
			Price:      product.Price,
			Quantity:   item.Quantity,
			TotalPrice: total,
		})

		response.TotalPrice += total
	}

	return &response, nil
}

// RemoveItem - удалить товар
func (s *CartService) RemoveItem(ctx context.Context, userID int, productID int) error {
	cart, err := s.storage.GetCart(ctx, userID)
	if err != nil {
		return err
	}

	var updated []model.CartItem

	for _, item := range cart.Items {
		if item.ProductID != productID {
			updated = append(updated, item)
		}
	}

	cart.Items = updated

	return s.storage.SaveCart(ctx, *cart)
}

// ClearCart - очистить корзину
func (s *CartService) ClearCart(ctx context.Context, userID int) error {
	return s.storage.ClearCart(ctx, userID)
}