package response

import (
	"food-probnik/internal/app_error"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Data  interface{} `json:"data"`
	Error string      `json:"error"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(200, Response{
		Data:  data,
		Error: "",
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