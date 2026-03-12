package app_error

import "net/http"

var (

	ErrRestaurantNotFound = &AppError{
		Code:    "RESTAURANT_NOT_FOUND",
		Message: "restaurant not found",
		Status:  http.StatusNotFound,
	}

	ErrUnauthorized = &AppError{
		Code:    "UNAUTHORIZED",
		Message: "unauthorized",
		Status:  http.StatusUnauthorized,
	}

	ErrInvalidInput = &AppError{
		Code:    "INVALID_INPUT",
		Message: "invalid input",
		Status:  http.StatusBadRequest,
	}

	ErrInternal = &AppError{
		Code:    "INTERNAL_ERROR",
		Message: "internal server error",
		Status:  http.StatusInternalServerError,
	}
)