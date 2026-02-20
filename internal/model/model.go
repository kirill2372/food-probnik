package model

// Restaurant — структура, описывающая ресторан в нашей системе
type Restaurant struct {
	ID      int    `json:"id"`      // уникальный идентификатор ресторана
	Name    string `json:"name"`    // название ресторана
	Address string `json:"address"` // адрес ресторана
}

// Здесь будут структуры для ресторана, блюда, пользователя и заказа
