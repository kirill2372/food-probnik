package model

// Restaurant — структура, описывающая ресторан в нашей системе
type Restaurant struct {
	ID      int    `json:"id"`      // уникальный идентификатор ресторана
	Name    string `json:"name"`    // название ресторана
	Address string `json:"address"` // адрес ресторана
}
// CreateRestaurantRequest — структура для запроса создания ресторана
type CreateRestaurantRequest struct {
	Name    string `json:"name"`    // Название ресторана, приходит от клиента
	Address string `json:"address"` // Адрес ресторана, приходит от клиента
}
// Здесь будут структуры для ресторана, блюда, пользователя и заказа
