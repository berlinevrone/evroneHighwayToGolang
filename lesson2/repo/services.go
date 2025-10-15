package repo

import (
	"errors"
	"fmt"
	"github.com/google/uuid"
	"time"
)

var (
	ErrRequiredFields = errors.New("pass all required fields")
	ErrInvalidRole    = errors.New("role is invalid")
)

type UserService struct {
	UserRepo UserRepository
}

func (u UserService) CreateUser(name, email string, role Role) (*User, error) {
	if name == "" || email == "" {
		return nil, ErrRequiredFields
	}
	if _, ok := validRoles[role]; !ok {
		return nil, ErrInvalidRole
	}

	user := &User{ID: uuid.New(), Name: name, Email: email, Role: role, CreatedAt: time.Now().UTC()}

	user, err := u.UserRepo.Save(*user)
	if err != nil {
		return nil, fmt.Errorf("failed to save user: %w", err)
	}
	return user, nil
}

func (u UserService) GetUser(id uuid.UUID) (*User, error) {
	user, err := u.UserRepo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}
	return user, nil
}

func (u UserService) ListUsers() []*User {
	users := u.UserRepo.FindAll()
	return users
}

func (u UserService) RemoveUser(id uuid.UUID) error {
	err := u.UserRepo.DeleteByID(id)
	if errors.Is(err, ErrDoesNotExist) {
		return fmt.Errorf("user with ID %s does not exist", id)
	}
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}

func (u UserService) FindByRole(role Role) []*User {
	users := u.UserRepo.FindAll()
	var matchingUsers []*User
	for _, user := range users {
		if user.Role == role {
			matchingUsers = append(matchingUsers, user)
		}
	}
	return matchingUsers
}

func NewUserService(repo UserRepository) *UserService {
	return &UserService{UserRepo: repo}
}
