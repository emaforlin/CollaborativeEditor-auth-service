package service

import (
	"errors"
	"fmt"

	"github.com/emaforlin/ce-auth-service/models"
	"github.com/emaforlin/ce-auth-service/repository"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repository repository.UserRepository) *UserService {
	return &UserService{repo: repository}
}

func (u *UserService) RegisterUser(body RegisterUserDto) error {
	hashedPassword, err := hashPassword(body.Password)

	if err != nil {
		return fmt.Errorf("invalid password")
	}

	err = u.repo.CreateUser(models.User{
		Email:        body.Email,
		Name:         body.Name,
		PasswordHash: hashedPassword,
	})

	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return fmt.Errorf("email already taken")
		}
		return fmt.Errorf("failed to register user")
	}
	return nil
}

func hashPassword(plain string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	return string(hash), err
}
