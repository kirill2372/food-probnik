package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"food-probnik/internal/dto"
	"food-probnik/internal/service"
	"food-probnik/internal/auth"
	"food-probnik/internal/response"  // 👈 ДОБАВЛЕН ИМПОРТ
)

type AuthHandler struct {
	svc *service.UserService
}

func NewAuthHandler(svc *service.UserService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

// ---------------------------
// POST /auth/register
// ---------------------------
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}

	if strings.TrimSpace(req.Email) == "" || strings.TrimSpace(req.Password) == "" {
		response.Error(c, http.StatusBadRequest, "email and password are required")
		return
	}

	user, err := h.svc.Register(req.Email, req.Password)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "could not create user: "+err.Error())
		return
	}

	response.Success(c, gin.H{
		"id":    user.ID,
		"email": user.Email,
	})
}

// ---------------------------
// POST /auth/login
// ---------------------------
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}

	if strings.TrimSpace(req.Email) == "" || strings.TrimSpace(req.Password) == "" {
		response.Error(c, http.StatusBadRequest, "email and password are required")
		return
	}

	user, err := h.svc.Login(req.Email, req.Password)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "invalid email or password")
		return
	}

	// 🔐 Генерация JWT
	token, err := auth.GenerateToken(user.ID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "could not generate token")
		return
	}

	response.Success(c, gin.H{
		"id":    user.ID,
		"email": user.Email,
		"token": token,
	})
}