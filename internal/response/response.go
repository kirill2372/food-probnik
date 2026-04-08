package response

import (
	"net/http"
	"food-probnik/internal/app_error"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Data  interface{} `json:"data,omitempty"`
	Error string      `json:"error,omitempty"`
}

type Meta struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(200, Response{
		Data:  data,
		Error: "",
	})
}
// ✨ Новый helper для ответов с пагинацией
func SuccessWithMeta(c *gin.Context, data interface{}, meta Meta) {
	c.JSON(http.StatusOK, gin.H{
		"data":  data,
		"meta":  meta,
		"error": "",
	})
}

func Error(c *gin.Context, status int, message string) {
	c.JSON(status, Response{
		Data:  nil,
		Error: message,
	})
}

func HandleError(c *gin.Context, err error) {

	appErr, ok := err.(*app_error.AppError)

	if ok {
		Error(c, appErr.Status, appErr.Message)
		return
	}

	Error(c, 500, "internal server error")
}