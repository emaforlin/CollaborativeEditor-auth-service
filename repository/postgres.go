package repository

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/emaforlin/ce-auth-service/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type PostgresRepositoryImpl struct {
	db *gorm.DB
}

func NewPostgresRepository(user string, pass string, host string, port int, dbname string) *PostgresRepositoryImpl {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=UTC", host, user, pass, dbname, port)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		TranslateError: true,
		Logger:         logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		log.Fatal("Failed database connection", err)
	}

	return &PostgresRepositoryImpl{
		db: db,
	}
}

// GetDB returns the underlying GORM database instance
func (p *PostgresRepositoryImpl) GetDB() *gorm.DB {
	return p.db
}

// CreateUser creates a new user in the database
func (p *PostgresRepositoryImpl) CreateUser(user models.User) error {
	ctx := context.Background()

	if err := gorm.G[models.User](p.db).Create(ctx, &user); err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

// GetUserByID retrieves a user by their ID
func (p *PostgresRepositoryImpl) GetUserByID(id string) (*models.User, error) {
	ctx := context.Background()

	user, err := gorm.G[models.User](p.db).Where("id = ?", id).First(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}
	return &user, nil
}

// GetUserByEmail retrieves a user by their email
func (p *PostgresRepositoryImpl) GetUserByEmail(email string) (*models.User, error) {
	ctx := context.Background()

	user, err := gorm.G[models.User](p.db).Where("email = ?", email).First(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to find user: %w", err)
	}
	return &user, nil
}

// UpdateUser updates an existing user in the database
func (p *PostgresRepositoryImpl) UpdateUser(user models.User) error {
	ctx := context.Background()

	if _, err := gorm.G[models.User](p.db).Where("id = ?", user.ID).Updates(ctx, user); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	return nil
}

// DeleteUser deletes a user from the database
func (p *PostgresRepositoryImpl) DeleteUser(id string) error {
	ctx := context.Background()

	if _, err := gorm.G[models.User](p.db).Where("id = ?", id).Delete(ctx); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}

// ListUsers retrieves all users with optional pagination
func (p *PostgresRepositoryImpl) ListUsers(limit, offset int) (users []models.User, err error) {
	ctx := context.Background()

	users, err = gorm.G[models.User](p.db).Limit(limit).Offset(offset).Find(ctx)
	if err != nil {
		err = fmt.Errorf("failed to list users: %w", err)
	}
	return
}
