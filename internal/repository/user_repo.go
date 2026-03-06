package repository

import (
	"crypto-price-server/internal/domain"
	"errors"
	"sync"
)

var (
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrUserNotFound      = errors.New("user not found")
)

type UserRepository struct {
	mu    sync.RWMutex
	users map[string]domain.User
}

func NewUserRepository() *UserRepository {
	return &UserRepository{
		users: make(map[string]domain.User),
	}

}

func (r *UserRepository) Create(User domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.users[User.Username]; exists {
		return ErrUserAlreadyExists
	}

	r.users[User.Username] = User
	return nil
}

func (r *UserRepository) GetByUsername(username string) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	user, exists := r.users[username]
	if !exists {
		return domain.User{}, ErrUserNotFound
	}
	return user, nil
}
