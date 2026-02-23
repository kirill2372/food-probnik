package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"food-probnik/internal/model"
	"food-probnik/internal/service"
)

// ---------------------------
// Handler для ресторанов
// ---------------------------
type RestaurantHandler struct {
	svc *service.RestaurantService // сервис для работы с бизнес-логикой
}

// Конструктор Handler
func NewRestaurantHandler(svc *service.RestaurantService) *RestaurantHandler {
	return &RestaurantHandler{svc: svc}
}

// GET /restaurants
func (h *RestaurantHandler) GetRestaurants(c *gin.Context) {
	// Получаем все рестораны через сервис
	c.JSON(http.StatusOK, h.svc.GetAll())
}

// GET /restaurants/:id
func (h *RestaurantHandler) GetRestaurantByID(c *gin.Context) {
	// Получаем ID из URL
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID должен быть числом"})
		return
	}

	// Берём ресторан через сервис
	r, ok := h.svc.GetByID(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Ресторан не найден"})
		return
	}

	c.JSON(http.StatusOK, r)
}

// POST /restaurants
func (h *RestaurantHandler) CreateRestaurant(c *gin.Context) {
	// Привязываем JSON из тела запроса
	var req model.CreateRestaurantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Если ошибка валидации
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Создаём ресторан через сервис
	r := h.svc.Create(req.Name, req.Address)

	// Возвращаем созданный ресторан с HTTP 201
	c.JSON(http.StatusCreated, r)
}

// PUT /restaurants/:id
func (h *RestaurantHandler) UpdateRestaurant(c *gin.Context) {
	// Получаем ID из URL
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID должен быть числом"})
		return
	}

	// Привязываем JSON
	var req model.UpdateRestaurantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Обновляем ресторан через сервис
	r, ok := h.svc.Update(id, req.Name, req.Address)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Ресторан не найден"})
		return
	}

	c.JSON(http.StatusOK, r)
}

// DELETE /restaurants/:id
func (h *RestaurantHandler) DeleteRestaurant(c *gin.Context) {
	// Получаем ID из URL
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID должен быть числом"})
		return
	}

	// Удаляем ресторан через сервис
	if !h.svc.Delete(id) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Ресторан не найден"})
		return
	}

	// Возвращаем 204 No Content
	c.Status(http.StatusNoContent)
}
