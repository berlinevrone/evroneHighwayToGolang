package repo

import (
	"errors"
	"github.com/google/uuid"
	"maps"
	"slices"
	"sync"
)

var (
	ErrAlreadyExists = errors.New("object with this ID already exists")
	ErrDoesNotExist  = errors.New("object with this ID does not exist")
)

type UserRepository interface {
	Save(user User) (*User, error)
	FindByID(id uuid.UUID) (*User, error)
	FindAll() []*User
	DeleteByID(id uuid.UUID) error
}

type InMemoryUserRepo struct {
	users map[uuid.UUID]*User
	mu    *sync.Mutex
}

func (u *InMemoryUserRepo) Save(user User) (*User, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	if _, ok := u.users[user.ID]; ok {
		return nil, ErrAlreadyExists
	}
	u.users[user.ID] = &user
	return &user, nil
}

func (u *InMemoryUserRepo) FindByID(id uuid.UUID) (*User, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	if user, ok := u.users[id]; ok {
		return user, nil
	}
	return nil, ErrDoesNotExist
}

func (u *InMemoryUserRepo) FindAll() []*User {
	u.mu.Lock()
	defer u.mu.Unlock()

	users := slices.Collect(maps.Values(u.users))
	if users == nil {
		return []*User{}
	}
	return users
}

func (u *InMemoryUserRepo) DeleteByID(id uuid.UUID) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	if _, exists := u.users[id]; !exists {
		return ErrDoesNotExist
	}

	delete(u.users, id)
	return nil
}

type MockUserRepo struct{}

func (u MockUserRepo) Save(user User) (*User, error) {
	return nil, nil
}

func (u MockUserRepo) FindByID(id uuid.UUID) (*User, error) {
	return nil, nil
}

func (u MockUserRepo) FindAll() []*User {
	return nil
}

func (u MockUserRepo) DeleteByID(id uuid.UUID) error {
	return nil
}
