package service

import (
	"context"
	"errors"

	"food-probnik/internal/model"
	"food-probnik/internal/storage"
)

// OrderService
type OrderService struct {
	orderStorage   *storage.OrderStorage
	cartStorage    *storage.CartStorage
	productService *ProductService
}

// NewOrderService
func NewOrderService(
	orderStorage *storage.OrderStorage,
	cartStorage *storage.CartStorage,
	productService *ProductService,
) *OrderService {
	return &OrderService{
		orderStorage:   orderStorage,
		cartStorage:    cartStorage,
		productService: productService,
	}
}

// CreateOrder - оформление заказа
func (s *OrderService) CreateOrder(ctx context.Context, userID int) (int, error) {

	// -----------------------------
	// 1. получаем корзину
	// -----------------------------

	cart, err := s.cartStorage.GetCart(ctx, userID)
	if err != nil {
		return 0, err
	}

	if len(cart.Items) == 0 {
		return 0, errors.New("cart is empty")
	}

	// -----------------------------
	// 2. формируем заказ
	// -----------------------------

	var total int
	var items []model.OrderItem

	for _, item := range cart.Items {

		product, err := s.productService.GetByID(ctx, item.ProductID)
		if err != nil {
			continue
		}

		total += product.Price * item.Quantity

		items = append(items, model.OrderItem{
			ProductID: product.ID,
			Quantity:  item.Quantity,
			Price:     product.Price,
		})
	}

	// -----------------------------
	// 3. сохраняем заказ
	// -----------------------------

	orderID, err := s.orderStorage.CreateOrder(ctx, model.Order{
		UserID:     userID,
		TotalPrice: total,
	}, items)

	if err != nil {
		return 0, err
	}

	// -----------------------------
	// 4. очищаем корзину
	// -----------------------------

	_ = s.cartStorage.ClearCart(ctx, userID)

	return orderID, nil
}
// GetOrders - список заказов пользователя
func (s *OrderService) GetOrders(ctx context.Context, userID int) ([]model.Order, error) {
	return s.orderStorage.GetOrdersByUser(ctx, userID)
}

// GetOrderByID - заказ + items
func (s *OrderService) GetOrderByID(ctx context.Context, userID int, orderID int) (*model.Order, []model.OrderItem, error) {

	// -----------------------------
	// 1. получаем заказ (с проверкой владельца)
	// -----------------------------

	order, err := s.orderStorage.GetOrderByID(ctx, orderID, userID)
	if err != nil {
		return nil, nil, errors.New("order not found")
	}

	// -----------------------------
	// 2. получаем items
	// -----------------------------

	items, err := s.orderStorage.GetOrderItems(ctx, orderID)
	if err != nil {
		return nil, nil, err
	}

	return order, items, nil
}
// UpdateStatus - смена статуса заказа
func (s *OrderService) UpdateStatus(ctx context.Context, userID int, orderID int, newStatus string) error {

	// -----------------------------
	// 1. получаем заказ (и проверяем владельца)
	// -----------------------------

	order, err := s.orderStorage.GetOrderByID(ctx, orderID, userID)
	if err != nil {
		return errors.New("order not found")
	}

	current := order.Status

	// -----------------------------
	// 2. валидируем переходы
	// -----------------------------

	valid := false

	switch current {

	case "pending":
		if newStatus == "paid" || newStatus == "cancelled" {
			valid = true
		}

	case "paid":
		if newStatus == "delivered" {
			valid = true
		}

	case "delivered":
		valid = false

	case "cancelled":
		valid = false
	}

	if !valid {
		return errors.New("invalid status transition")
	}

	// -----------------------------
	// 3. обновляем
	// -----------------------------

	return s.orderStorage.UpdateStatus(ctx, orderID, newStatus)
}