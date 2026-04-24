package handler

import (
	"net/http"
	"strconv"
	"strings"

	"food-probnik/internal/dto"
	"food-probnik/internal/response"
	"food-probnik/internal/service"

	"github.com/gin-gonic/gin"
)

type RestaurantHandler struct {
	svc *service.RestaurantService
}

func NewRestaurantHandler(svc *service.RestaurantService) *RestaurantHandler {
	return &RestaurantHandler{svc: svc}
}

// ---------------------------
// GET /restaurants
// ---------------------------
// @Summary Получить список ресторанов
// @Description Возвращает список ресторанов
// @Tags restaurants
// @Produce json
// @Success 200 {object} response.Response
// @Router /restaurants [get]
func (h *RestaurantHandler) GetRestaurants(c *gin.Context) {

	var query dto.PaginationQuery

	if err := c.ShouldBindQuery(&query); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid query params")
		return
	}

	// значения по умолчанию
	if query.Page <= 0 {
		query.Page = 1
	}

	if query.Limit <= 0 {
		query.Limit = 10
	}

	// 🔥 защита (production best practice)
	if query.Limit > 100 {
		query.Limit = 100
	}

	// считаем offset
	offset := (query.Page - 1) * query.Limit

restaurants, total, err := h.svc.GetAll(
	query.Limit,
	offset,
	query.Name,
	query.Address,
	query.Sort,
	query.Order,
)

	// получаем данные + total
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to fetch restaurants")
		return
	}

	// собираем meta
	meta := response.Meta{
		Page:  query.Page,
		Limit: query.Limit,
		Total: total,
	}

	// возвращаем новый формат
	response.SuccessWithMeta(c, restaurants, meta)
}

// ---------------------------
// GET /restaurants/{id}
// ---------------------------
// @Summary Получить ресторан
// @Description Возвращает ресторан по ID
// @Tags restaurants
// @Produce json
// @Param id path int true "Restaurant ID"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Response
//@Router /restaurants/{id} [get]
func (h *RestaurantHandler) GetRestaurantByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid id format")
		return
	}

	r, err := h.svc.GetByID(id)
	if err != nil {
		response.Error(c, http.StatusNotFound, "restaurant not found")
		return
	}

	response.Success(c, r)
}

// @Summary Создать ресторан
// @Description Создаёт новый ресторан (только для авторизованных пользователей)
// @Tags restaurants
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param input body dto.CreateRestaurantRequest true "Данные ресторана"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 403 {object} response.Response
// @Router /restaurants [post]
func (h *RestaurantHandler) CreateRestaurant(c *gin.Context) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	userID, ok := userIDValue.(int64)
	if !ok {
		response.Error(c, http.StatusInternalServerError, "invalid user id type")
		return
	}

	var req dto.CreateRestaurantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Address) == "" {
		response.Error(c, http.StatusBadRequest, "name and address are required")
		return
	}

	r, err := h.svc.Create(req.Name, req.Address, userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to create restaurant: "+err.Error())
		return
	}

	response.Success(c, r)
}

// PUT /restaurants/:id
func (h *RestaurantHandler) UpdateRestaurant(c *gin.Context) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	userID, ok := userIDValue.(int64)
	if !ok {
		response.Error(c, http.StatusInternalServerError, "invalid user id type")
		return
	}

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid restaurant id format")
		return
	}

	var req dto.UpdateRestaurantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}

	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Address) == "" {
		response.Error(c, http.StatusBadRequest, "name and address are required")
		return
	}

	r, err := h.svc.Update(id, req.Name, req.Address, userID)
	if err != nil {
		if err == service.ErrForbidden {
			response.Error(c, http.StatusForbidden, "you are not the owner of this restaurant")
			return
		}
		response.Error(c, http.StatusNotFound, "restaurant not found")
		return
	}

	response.Success(c, r)
}

// DELETE /restaurants/:id
func (h *RestaurantHandler) DeleteRestaurant(c *gin.Context) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	userID, ok := userIDValue.(int64)
	if !ok {
		response.Error(c, http.StatusInternalServerError, "invalid user id type")
		return
	}

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid restaurant id format")
		return
	}

	err = h.svc.Delete(id, userID)
	if err != nil {
		if err == service.ErrForbidden {
			response.Error(c, http.StatusForbidden, "you are not the owner of this restaurant")
			return
		}
		response.Error(c, http.StatusNotFound, "restaurant not found")
		return
	}

	response.Success(c, gin.H{"message": "restaurant deleted successfully"})
}