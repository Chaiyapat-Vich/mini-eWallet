package service

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/Chaiyapat-Vich/mini-eWallet/model"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type UserStore interface {
	CreateUser(user *model.User) error
	GetUserByEmail(email string) (*model.User, error)
}

type AuthService struct {
	store UserStore
	jwtSecret []byte
}

func NewAuthService(store UserStore) *AuthService {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-secret-change-me"
	}
	return  &AuthService{
		store: store,
		jwtSecret: []byte(secret),
	}
}

func (s * AuthService) Register(email, password string) (*model.User, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		ID: fmt.Sprintf("usr_%d", time.Now().UnixNano()),
		Email: email,
		PasswordHash: string(hashed),
		CreatedAt: time.Now(),
	}

	if err := s.store.CreateUser(user); err != nil {
		return nil, err
	}
	
	return user, nil
}

func (s * AuthService) Login(email, password string) (string, error) {
	user, err := s.store.GetUserByEmail(email)
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", errors.New("invalid email or password")
	}

	claims := jwt.MapClaims{
		"sub": user.ID,
		"email": user.Email,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
		"iat":   time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}