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

// ---------------------------
// POST /cart/add
// ---------------------------
// @Summary Добавить товар в корзину
// @Description Добавляет продукт в корзину
// @Tags cart
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param input body dto.AddItemRequest true "Данные корзины"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /cart/add [post]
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

// ---------------------------
// GET /cart
// ---------------------------
// @Summary Получить корзину
// @Description Возвращает корзину пользователя
// @Tags cart
// @Security BearerAuth
// @Produce json
// @Success 200 {object} response.Response
// @Router /cart [get]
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