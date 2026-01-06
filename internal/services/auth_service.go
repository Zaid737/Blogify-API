package services

import (
	"time"

	"github.com/Zaid737/Blogify-API/internal/models"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userService *UserService
	secret      string
}

func NewAuthService(us *UserService, secret string) *AuthService {
	return &AuthService{
		userService: us,
		secret:      secret,
	}
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func comparePassword(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

func (a *AuthService) Register(user models.User) (models.User, error) {
	if user.Password == "" {
		return user, models.ErrInvalidInput
	}

	hashed, err := hashPassword(user.Password)
	if err != nil {
		return user, err
	}

	user.Password = hashed
	return a.userService.CreateUser(user)
}

func (a *AuthService) Login(email, password string) (string, error) {
	user, err := a.userService.GetUserByEmail(email)
	if err != nil {
		return "", err
	}

	if err := comparePassword(user.Password, password); err != nil {
		return "", models.ErrInvalidInput
	}

	claims := jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signed, err := token.SignedString([]byte(a.secret))
	if err != nil {
		return "", err
	}

	return signed, nil
}
