package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"food-probnik/internal/model"
	"food-probnik/internal/response"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupRouter(authHandler *AuthHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	
	auth := r.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
	}
	return r
}

func TestAuthHandler_Register(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    map[string]string
		mockRegister   func(email, password string) (model.User, error)
		expectedStatus int
		expectedError  string
	}{
		{
			name: "success",
			requestBody: map[string]string{
				"email":    "test@example.com",
				"password": "123456",
			},
			mockRegister: func(email, password string) (model.User, error) {
				return model.User{ID: 1, Email: email}, nil
			},
			expectedStatus: http.StatusOK,
			expectedError:  "",
		},
		{
			name: "user already exists",
			requestBody: map[string]string{
				"email":    "existing@example.com",
				"password": "123456",
			},
			mockRegister: func(email, password string) (model.User, error) {
				return model.User{}, errors.New("user already exists")
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "could not create user: user already exists",
		},
		{
			name: "invalid json (missing password)",
			requestBody: map[string]string{
				"email": "test@example.com",
			},
			mockRegister: nil,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "invalid request body",
		},
		{
    name: "empty email",
    requestBody: map[string]string{
        "email":    "",
        "password": "123456",
    },
    mockRegister:   nil,
    expectedStatus: http.StatusBadRequest,
    expectedError:  "invalid request body",  // 👈 изменено
},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &MockUserService{
				RegisterFunc: tt.mockRegister,
			}
			handler := NewAuthHandler(mockService)
			router := setupRouter(handler)

			jsonBody, _ := json.Marshal(tt.requestBody)
			req, _ := http.NewRequest("POST", "/auth/register", bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var resp response.Response
			err := json.Unmarshal(w.Body.Bytes(), &resp)
			assert.NoError(t, err)

			if tt.expectedError != "" {
				assert.Contains(t, resp.Error, tt.expectedError)
			} else {
				assert.Empty(t, resp.Error)
				assert.NotNil(t, resp.Data)
			}
		})
	}
}

func TestAuthHandler_Login(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    map[string]string
		mockLogin      func(email, password string) (*model.User, error)
		expectedStatus int
		expectedError  string
	}{
		{
			name: "success",
			requestBody: map[string]string{
				"email":    "test@example.com",
				"password": "123456",
			},
			mockLogin: func(email, password string) (*model.User, error) {
				return &model.User{ID: 1, Email: email}, nil
			},
			expectedStatus: http.StatusOK,
			expectedError:  "",
		},
		{
			name: "invalid credentials",
			requestBody: map[string]string{
				"email":    "test@example.com",
				"password": "wrong",
			},
			mockLogin: func(email, password string) (*model.User, error) {
				return nil, errors.New("invalid email or password")
			},
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "invalid email or password",
		},
		{
			name: "missing email",
			requestBody: map[string]string{
				"password": "123456",
			},
			mockLogin:      nil,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "invalid request body",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &MockUserService{
				LoginFunc: tt.mockLogin,
			}
			handler := NewAuthHandler(mockService)
			router := setupRouter(handler)

			jsonBody, _ := json.Marshal(tt.requestBody)
			req, _ := http.NewRequest("POST", "/auth/login", bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var resp response.Response
			err := json.Unmarshal(w.Body.Bytes(), &resp)
			assert.NoError(t, err)

			if tt.expectedError != "" {
				assert.Contains(t, resp.Error, tt.expectedError)
			} else {
				assert.Empty(t, resp.Error)
				// Проверяем, что в data есть token
				data, ok := resp.Data.(map[string]interface{})
				assert.True(t, ok)
				assert.NotEmpty(t, data["token"])
			}
		})
	}
}