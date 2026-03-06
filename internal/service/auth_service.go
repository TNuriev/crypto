package service

import (
	"crypto-price-server/internal/domain"
	"errors"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type UserRepository interface {
	Create(user domain.User) error
	GetByUsername(username string) (domain.User, error)
}

type AuthService struct {
	userRepo UserRepository
	jwt      JWTManager
}

func NewAuthService(userRepo UserRepository, jwt JWTManager) *AuthService {
	return &AuthService{
		userRepo: userRepo,
		jwt:      jwt,
	}
}

type JWTManager interface {
	Generate(username string) (string, error)
}

func (s *AuthService) Register(username, password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return "", err
	}

	user := domain.User{
		Username:     username,
		PasswordHash: string(hash),
	}

	if err := s.userRepo.Create(user); err != nil {
		return "", err
	}

	return s.jwt.Generate(username)
}

func (s *AuthService) Login(username, password string) (string, error) {
	user, err := s.userRepo.GetByUsername(username)
	if err != nil {
		return "", ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	); err != nil {
		return "", ErrInvalidCredentials
	}

	return s.jwt.Generate(username)
}
