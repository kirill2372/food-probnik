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

// ProductHandler
type ProductHandler struct {
	service *service.ProductService
}

// NewProductHandler
func NewProductHandler(service *service.ProductService) *ProductHandler {
	return &ProductHandler{service: service}
}

// Create - создать продукт
func (h *ProductHandler) Create(c *gin.Context) {
	var req dto.CreateProductRequest

	// валидируем входные данные
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	id, err := h.service.Create(c.Request.Context(), model.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		CategoryID:  req.CategoryID,
	})

	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, id)
}

// GetByCategory
func (h *ProductHandler) GetByCategory(c *gin.Context) {
	categoryID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid category id")
		return
	}

	products, err := h.service.GetByCategory(c.Request.Context(), categoryID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, products)
}