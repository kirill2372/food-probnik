package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"food-probnik/internal/model"
	"food-probnik/internal/service"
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
func (h *RestaurantHandler) GetRestaurants(c *gin.Context) {
	restaurants := h.svc.GetAll()
	c.JSON(http.StatusOK, restaurants)
}

// ---------------------------
// GET /restaurants/:id
// ---------------------------
func (h *RestaurantHandler) GetRestaurantByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	r, ok := h.svc.GetByID(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "restaurant not found"})
		return
	}

	c.JSON(http.StatusOK, r)
}

// ---------------------------
// POST /restaurants
// ---------------------------
func (h *RestaurantHandler) CreateRestaurant(c *gin.Context) {
	var req model.CreateRestaurantRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	// простая валидация
	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Address) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name and address are required"})
		return
	}

	r := h.svc.Create(req.Name, req.Address)

	c.JSON(http.StatusCreated, r)
}

// ---------------------------
// PUT /restaurants/:id
// ---------------------------
func (h *RestaurantHandler) UpdateRestaurant(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req model.UpdateRestaurantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Address) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name and address are required"})
		return
	}

	r, ok := h.svc.Update(id, req.Name, req.Address)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "restaurant not found"})
		return
	}

	c.JSON(http.StatusOK, r)
}

// ---------------------------
// DELETE /restaurants/:id
// ---------------------------
func (h *RestaurantHandler) DeleteRestaurant(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if !h.svc.Delete(id) {
		c.JSON(http.StatusNotFound, gin.H{"error": "restaurant not found"})
		return
	}

	c.Status(http.StatusNoContent)
}
