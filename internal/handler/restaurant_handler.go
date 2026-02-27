package handler

import (
	"net/http"
	"strconv"
	"strings"

	"food-probnik/internal/model"
	"food-probnik/internal/service"

	"github.com/gin-gonic/gin"
)

// ---------------------------
// Handler для ресторанов
// ---------------------------
type RestaurantHandler struct {
	svc *service.RestaurantService
}

// Конструктор
func NewRestaurantHandler(svc *service.RestaurantService) *RestaurantHandler {
	return &RestaurantHandler{svc: svc}
}

// GET /restaurants
func (h *RestaurantHandler) GetRestaurants(c *gin.Context) {
	restaurants, _ := h.svc.GetAll()
	c.JSON(http.StatusOK, restaurants)
}

// GET /restaurants/:id
func (h *RestaurantHandler) GetRestaurantByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	r, err := h.svc.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "restaurant not found"})
		return
	}

	c.JSON(http.StatusOK, r)
}

// POST /restaurants
func (h *RestaurantHandler) CreateRestaurant(c *gin.Context) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	userID := userIDValue.(int)

	var req model.CreateRestaurantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Address) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name and address are required"})
		return
	}

	r, err := h.svc.Create(req.Name, req.Address, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, r)
}

// PUT /restaurants/:id
// PUT /restaurants/:id
func (h *RestaurantHandler) UpdateRestaurant(c *gin.Context) {
	// 1️⃣ Получаем user_id из JWT
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	userID := userIDValue.(int)

	// 2️⃣ Получаем ID ресторана из URL
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid restaurant id"})
		return
	}

	// 3️⃣ Привязываем JSON с новым именем и адресом
	var req model.UpdateRestaurantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Address) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name and address are required"})
		return
	}

	// 4️⃣ Вызываем сервис для обновления
	r, err := h.svc.Update(id, req.Name, req.Address, userID)
	if err != nil {
		if err == service.ErrForbidden {
			c.JSON(http.StatusForbidden, gin.H{"error": "you are not the owner"})
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "restaurant not found"})
		return
	}

	c.JSON(http.StatusOK, r)
}
// DELETE /restaurants/:id
// DELETE /restaurants/:id
func (h *RestaurantHandler) DeleteRestaurant(c *gin.Context) {
	// 1️⃣ Получаем user_id из JWT
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	userID := userIDValue.(int)

	// 2️⃣ Получаем ID ресторана из URL
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid restaurant id"})
		return
	}

	// 3️⃣ Вызываем сервис для удаления
	err = h.svc.Delete(id, userID)
	if err != nil {
		if err == service.ErrForbidden {
			c.JSON(http.StatusForbidden, gin.H{"error": "you are not the owner"})
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "restaurant not found"})
		return
	}

	c.Status(http.StatusNoContent)
}