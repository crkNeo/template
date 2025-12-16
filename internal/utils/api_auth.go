package utils

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"time"
)

func GenerateJWTToken(userId string) (string, error) {
	secretKey := []byte("star_bridge_is_best!")

	token := jwt.New(jwt.SigningMethodHS256)

	claims := token.Claims.(jwt.MapClaims)
	claims["userId"] = userId
	claims["exp"] = time.Now().Add(time.Hour * 24).Unix()

	tokenString, err := token.SignedString(secretKey)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func CheckAdmin(c *gin.Context, id int) bool {
	fmt.Println("Checking admin with ID:", id)
	if c.GetString("adminId") != fmt.Sprintf("%d", id) {
		FailedResponse(c, -1, "Id not match")
		return false
	}

	return true
}

func CheckId(c *gin.Context, id int) bool {
	if c.GetString("userId") != fmt.Sprintf("%d", id) {
		FailedResponse(c, -1, "Id not match")
		return false
	}
	return true
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
