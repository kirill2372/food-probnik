package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"food-probnik/internal/response"
	"food-probnik/internal/service"
	"food-probnik/internal/dto"
)

// OrderHandler
type OrderHandler struct {
	service *service.OrderService
}

// NewOrderHandler
func NewOrderHandler(service *service.OrderService) *OrderHandler {
	return &OrderHandler{service: service}
}

// ---------------------------
// POST /orders
// ---------------------------
// @Summary Создать заказ
// @Description Создает заказ из корзины
// @Tags orders
// @Security BearerAuth
// @Produce json
// @Success 201 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /orders [post]
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	userID := c.GetInt("user_id")

	orderID, err := h.service.CreateOrder(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, orderID)
}
// ---------------------------
// GET /orders
// ---------------------------
// @Summary Получить список заказов
// @Description Возвращает заказы пользователя
// @Tags orders
// @Security BearerAuth
// @Produce json
// @Success 200 {object} response.Response
// @Router /orders [get]
func (h *OrderHandler) GetOrders(c *gin.Context) {
	userID := c.GetInt("user_id")

	orders, err := h.service.GetOrders(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, orders)
}

// GetOrderByID
func (h *OrderHandler) GetOrderByID(c *gin.Context) {
	userID := c.GetInt("user_id") // 👈 ДОБАВИЛИ

	orderID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid order id")
		return
	}

	order, items, err := h.service.GetOrderByID(c.Request.Context(), userID, orderID)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}

	response.Success(c, gin.H{
		"order": order,
		"items": items,
	})
}
// UpdateStatus
func (h *OrderHandler) UpdateStatus(c *gin.Context) {
	userID := c.GetInt("user_id")

	orderID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid order id")
		return
	}

	var req dto.UpdateOrderStatusRequest

	// валидируем JSON
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	err = h.service.UpdateStatus(c.Request.Context(), userID, orderID, req.Status)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, "status updated")
}