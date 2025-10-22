package services

import (
	"errors"

	"golang.org/x/crypto/bcrypt"

	"github.com/yourusername/go-gin-api/auth"
	"github.com/yourusername/go-gin-api/database"
	"github.com/yourusername/go-gin-api/models"
)

type AuthService struct{}

func NewAuthService() *AuthService {
	return &AuthService{}
}

func (s *AuthService) Register(username, password string) error {
	var existing models.User
	database.DB.First(&existing, "username = ?", username)
	if existing.ID != 0 {
		return errors.New("username already exists")
	}

	hashed, _ := bcrypt.GenerateFromPassword([]byte(password), 14)
	user := models.User{Username: username, Password: string(hashed)}
	database.DB.Create(&user)
	return nil
}

func (s *AuthService) Login(username, password string) (string, error) {
	var user models.User
	database.DB.First(&user, "username = ?", username)
	if user.ID == 0 {
		return "", errors.New("invalid username or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", errors.New("invalid username or password")
	}

	token, err := auth.GenerateToken(user.Username)
	if err != nil {
		return "", errors.New("failed to generate token")
	}

	return token, nil
}
