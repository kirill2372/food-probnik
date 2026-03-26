package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"food-probnik/internal/dto"
	"food-probnik/internal/model"
	"food-probnik/internal/response"
	"food-probnik/internal/service"
)

// CartHandler - handler корзины
type CartHandler struct {
	service *service.CartService
}

// NewCartHandler - конструктор
func NewCartHandler(service *service.CartService) *CartHandler {
	return &CartHandler{
		service: service,
	}
}

// AddToCart - добавить товар
func (h *CartHandler) AddToCart(c *gin.Context) {
	userID := c.GetInt("user_id")

	var req dto.AddItemRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	err := h.service.AddItem(c.Request.Context(), userID, model.CartItem{
		ProductID: req.ProductID,
		Quantity:  req.Quantity,
	})

	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, "item added to cart")
}

// GetCart - получить корзину
func (h *CartHandler) GetCart(c *gin.Context) {
	userID := c.GetInt("user_id")

	cart, err := h.service.GetCart(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, cart)
}

// RemoveItem - удалить товар
func (h *CartHandler) RemoveItem(c *gin.Context) {
	userID := c.GetInt("user_id")

	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid product id")
		return
	}

	err = h.service.RemoveItem(c.Request.Context(), userID, productID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, "item removed")
}

// ClearCart - очистить корзину
func (h *CartHandler) ClearCart(c *gin.Context) {
	userID := c.GetInt("user_id")

	err := h.service.ClearCart(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, "cart cleared")
}