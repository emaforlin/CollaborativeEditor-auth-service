package repository

import (
	"fmt"
	"time"

	"github.com/emaforlin/ce-auth-service/models"
)

type MockUserRepository struct {
	// map[email]model.User
	db map[string]models.User
}

// CreateUser implements UserRepository.CreateUser
func (m *MockUserRepository) CreateUser(user models.User) error {
	if _, found := m.db[user.Email]; found {
		return fmt.Errorf("user already exists")
	}

	fmt.Printf("MockUserRepository: CreateUser called with user: ID=%s, Email=%s, Name=%s\n",
		user.ID, user.Email, user.Name)
	m.db[user.Email] = user
	return nil
}

// GetUserByID implements UserRepository.GetUserByID
func (m *MockUserRepository) GetUserByID(id string) (*models.User, error) {
	fmt.Printf("MockUserRepository: GetUserByID called with ID=%s\n", id)
	// Return a mock user
	return &models.User{
		ID:        id,
		Email:     "mock@example.com",
		Name:      "Mock User",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}, nil
}

// GetUserByEmail implements UserRepository.GetUserByEmail
func (m *MockUserRepository) GetUserByEmail(email string) (*models.User, error) {
	fmt.Printf("MockUserRepository: GetUserByEmail called with email=%s\n", email)
	if user, found := m.db[email]; found {
		return &user, nil
	}
	return nil, fmt.Errorf("user not found")
}

// UpdateUser implements UserRepository.UpdateUser
func (m *MockUserRepository) UpdateUser(user models.User) error {
	fmt.Printf("MockUserRepository: UpdateUser called with user: ID=%s, Email=%s, Name=%s\n",
		user.ID, user.Email, user.Name)
	return nil
}

// DeleteUser implements UserRepository.DeleteUser
func (m *MockUserRepository) DeleteUser(id string) error {
	fmt.Printf("MockUserRepository: DeleteUser called with ID=%s\n", id)
	return nil
}

// ListUsers implements UserRepository.ListUsers
func (m *MockUserRepository) ListUsers(limit, offset int) ([]models.User, error) {
	vals := make([]models.User, 0, len(m.db))
	for _, v := range m.db {
		vals = append(vals, v)
	}
	return vals, nil
}

func NewMockUserRepository() UserRepository {
	return &MockUserRepository{
		db: make(map[string]models.User),
	}
}
