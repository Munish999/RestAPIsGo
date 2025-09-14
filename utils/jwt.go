package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const secretKey = "supersecret"

func GenerateToken(email string, userId int64) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"email": email,
		"userId": userId,
		"exp":    time.Now().Add(time.Hour * 2).Unix()})
	return token.SignedString([]byte(secretKey))
}
func ValidateTOken(token string) (bool, int64, error) {
	Parsetoken, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		_, ok := token.Method.(*jwt.SigningMethodHMAC)
		if !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secretKey), nil
	})
	if err != nil {
		return false, -1, errors.New("could not parse token")
	}
	tokenIsValid := Parsetoken.Valid
	if !tokenIsValid {
		return false, -1, errors.New("could not parse token")
	}
	claims, _ := Parsetoken.Claims.(jwt.MapClaims)
	// if !ok {
	// 	return false, errors.New("Invalid token claims.")

	// }
	// email, ok := claims["email"].(string)
	// if !ok {
	// 	return false, errors.New("Invalid token email type.")

	// }
	userId := int64(claims["userId"].(float64))
	// if !ok {
	// 	return false, -1, errors.New("invalid token userId type")

	// }
	return true, userId, nil
}
