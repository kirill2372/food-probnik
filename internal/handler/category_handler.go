package handler

import (
	"net/http"
	"strconv"

	"food-probnik/internal/model"
	"food-probnik/internal/response"
	"food-probnik/internal/service"

	"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
	service *service.CategoryService
}

func NewCategoryHandler(service *service.CategoryService) *CategoryHandler {
	return &CategoryHandler{service: service}
}

// Создание категории
func (h *CategoryHandler) Create(c *gin.Context) {
	var input model.Category

	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	userIDInterface, exists := c.Get("userID")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	userID, ok := userIDInterface.(int64)
	if !ok {
		response.Error(c, http.StatusInternalServerError, "invalid user id type")
		return
	}

	category, err := h.service.CreateCategory(input, userID)
	if err != nil {
		switch err.Error() {
		case "forbidden":
			response.Error(c, http.StatusForbidden, "you don't have permission to create category in this restaurant")
		default:
			response.Error(c, http.StatusInternalServerError, "failed to create category: "+err.Error())
		}
		return
	}

	response.Success(c, category)
}

// Получить категории ресторана
func (h *CategoryHandler) GetByRestaurant(c *gin.Context) {
	restaurantIDParam := c.Param("id")
	restaurantID, err := strconv.ParseInt(restaurantIDParam, 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid restaurant id format")
		return
	}

	userIDInterface, exists := c.Get("userID")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	userID, ok := userIDInterface.(int64)
	if !ok {
		response.Error(c, http.StatusInternalServerError, "invalid user id type")
		return
	}

	categories, err := h.service.GetByRestaurant(restaurantID, userID)
	if err != nil {
		switch err.Error() {
		case "forbidden":
			response.Error(c, http.StatusForbidden, "you don't have permission to view categories of this restaurant")
		default:
			response.Error(c, http.StatusInternalServerError, "failed to fetch categories: "+err.Error())
		}
		return
	}

	response.Success(c, categories)
}