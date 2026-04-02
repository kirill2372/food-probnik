package auth

import (
	"time"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

// Секретный ключ (в проде хранить в ENV)
var jwtSecret = []byte(os.Getenv("JWT_SECRET"))

// Генерация токена
func GenerateToken(userID int64) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,               // id пользователя
		"exp":     time.Now().Add(24 * time.Hour).Unix(), // срок жизни 24ч
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(jwtSecret)
}

// Проверка токена
func ParseToken(tokenString string) (*jwt.Token, error) {
	return jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Проверяем алгоритм
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrTokenSignatureInvalid
		}
		return jwtSecret, nil
	})
}