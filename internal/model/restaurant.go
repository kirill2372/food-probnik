package model

// Restaurant — структура, описывающая ресторан в нашей системе
type Restaurant struct {
	ID      int    `json:"id"`      // уникальный идентификатор ресторана
	Name    string `json:"name"`    // название ресторана
	Address string `json:"address"` // адрес ресторана
	UserID int    `json:"user_id"`
}
// CreateRestaurantRequest — структура для запроса создания ресторана
type CreateRestaurantRequest struct {
	Name    string `json:"name" binding:"required,min=2,max=100"`    // Название ресторана, приходит от клиента
	Address string `json:"address" binding:"required,min=5,max=200"` // Адрес ресторана, приходит от клиента
}

type UpdateRestaurantRequest struct {
	Name    string `json:"name" binding:"required,min=2,max=100"`
	Address string `json:"address" binding:"required,min=5,max=200"`
}
// Здесь будут структуры для ресторана, блюда, пользователя и заказа
