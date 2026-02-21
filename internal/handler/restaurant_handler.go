package handler

import (
	"net/http"
	"strconv" // пакет для преобразования строки в число

	"github.com/gin-gonic/gin"
	"food-probnik/internal/model"
)

// Тестовые данные (пока без базы данных)
// Мы вынесли их за функцию, чтобы использовать в нескольких местах
var restaurants = []model.Restaurant{
	{
		ID:      1,
		Name:    "Pizza Palace",
		Address: "Berlin, Alexanderplatz 1",
	},
	{
		ID:      2,
		Name:    "Burger House",
		Address: "Berlin, Friedrichstrasse 10",
	},
	{
		ID:      3,
		Name:    "Sushi World",
		Address: "Berlin, Potsdamer Platz 5",
	},
}

// GetRestaurants — возвращает список всех ресторанов
func GetRestaurants(c *gin.Context) {

	// Отправляем JSON со статусом 200
	c.JSON(http.StatusOK, restaurants)
}

// GetRestaurantByID — возвращает один ресторан по ID
func GetRestaurantByID(c *gin.Context) {

	// Получаем параметр id из URL
	// Например: /restaurants/2 → id = "2"
	idParam := c.Param("id")

	// Преобразуем строку в число
	id, err := strconv.Atoi(idParam)

	// Если произошла ошибка преобразования (например id = "abc")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "ID должен быть числом",
		})
		return
	}

	// Ищем ресторан в нашем массиве
	for _, restaurant := range restaurants {

		// Если нашли совпадение по ID
		if restaurant.ID == id {
			c.JSON(http.StatusOK, restaurant)
			return
		}
	}

	// Если ресторан не найден — возвращаем 404
	c.JSON(http.StatusNotFound, gin.H{
		"error": "Ресторан не найден",
	})
}
// CreateRestaurant — создаёт новый ресторан из JSON, который прислал клиент
func CreateRestaurant(c *gin.Context) {

	// 1️⃣ Создаём переменную для запроса
	var req model.CreateRestaurantRequest

	// 2️⃣ Привязываем JSON из тела запроса к переменной req
	if err := c.ShouldBindJSON(&req); err != nil {
		// Если ошибка — возвращаем 400 с описанием ошибки
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 3️⃣ Создаём новый ресторан
	// ID = количество ресторанов + 1
	newRestaurant := model.Restaurant{
		ID:      len(restaurants) + 1,
		Name:    req.Name,
		Address: req.Address,
	}

	// 4️⃣ Добавляем новый ресторан в массив (пока в памяти)
	restaurants = append(restaurants, newRestaurant)

	// 5️⃣ Возвращаем созданный ресторан с HTTP статусом 201 (Created)
	c.JSON(http.StatusCreated, newRestaurant)
}
// Здесь будут функции, которые отвечают на HTTP-запросы
