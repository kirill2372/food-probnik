package dto

// UpdateOrderStatusRequest - смена статуса
type UpdateOrderStatusRequest struct {
	Status string `json:"status" binding:"required"`
}