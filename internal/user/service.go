package user

import (
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repository *UserRepository
}

func NewUserService(repository *UserRepository) *UserService {
	return &UserService{repository: repository}
}

func (s *UserService) CreateUser(user User) (*User, error) {

	if strings.TrimSpace(user.Name) == "" {
		return nil, errors.New("name is required")
	}

	if !strings.Contains(user.Email, "@") {
		return nil, errors.New("invalid email")
	}

	if len(user.Password) < 6 {
		return nil, errors.New("password must be at least 6 characters")
	}

	existing, err := s.repository.FindByEmail(user.Email)
	if err == nil && existing != nil {
		return nil, errors.New("email already registered")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user.Password = string(hashedPassword)

	err = s.repository.Create(&user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *UserService) FindUserById(id int) (*User, error) {

	user, err := s.repository.FindById(id)

	if err != nil {
		return nil, err
	}

	return user, nil
}
