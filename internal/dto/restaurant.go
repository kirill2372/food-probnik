package dto

type CreateRestaurantRequest struct {
	Name    string `json:"name" binding:"required,min=2,max=100"`
	Address string `json:"address" binding:"required,min=5,max=200"`
}

type UpdateRestaurantRequest struct {
	Name    string `json:"name" binding:"required,min=2,max=100"`
	Address string `json:"address" binding:"required,min=5,max=200"`
}