package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"food-probnik/internal/dto"
	"food-probnik/internal/service"  // 👈 нужно для интерфейса
	"food-probnik/internal/auth"
	"food-probnik/internal/response"
)

type AuthHandler struct {
	svc service.UserServiceInterface  // 👈 ИЗМЕНЕНО: теперь интерфейс
}

func NewAuthHandler(svc service.UserServiceInterface) *AuthHandler {  // 👈 ИЗМЕНЕНО
	return &AuthHandler{svc: svc}
}

// ---------------------------
// POST /auth/register
// ---------------------------
// @Summary Регистрация пользователя
// @Description Создаёт нового пользователя
// @Tags auth
// @Accept json
// @Produce json
// @Param input body dto.RegisterRequest true "данные пользователя"
// @Success 201 {object} dto.AuthResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 409 {object} dto.ErrorResponse
// @Router /auth/register [post]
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
// @Summary Авторизация пользователя
// @Description Логин пользователя и получение JWT
// @Tags auth
// @Accept json
// @Produce json
// @Param input body dto.LoginRequest true "данные для входа"
// @Success 200 {object} dto.AuthResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Router /auth/login [post]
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
	token, err := auth.GenerateToken(user.ID, user.Role)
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