package main

import (
	"log"
	"os"
	"strconv"

	"github.com/emaforlin/ce-auth-service/repository"
)

// Migrator handles database migrations using GORM AutoMigrate
type Migrator struct {
	repo *repository.PostgresRepositoryImpl
}

// NewMigrator creates a new migrator instance
func NewMigrator() *Migrator {
	// Get database connection parameters from environment variables
	user := getEnvOrDefault("DB_USER", "postgres")
	pass := getEnvOrDefault("DB_PASSWORD", "password")
	host := getEnvOrDefault("DB_HOST", "localhost")
	port := getPortFromEnv("DB_PORT", 5432)
	dbname := getEnvOrDefault("DB_NAME", "auth_service")

	repo := repository.NewPostgresRepository(user, pass, host, port, dbname)

	return &Migrator{
		repo: repo,
	}
}

// RunMigrations executes all database migrations
func (m *Migrator) RunMigrations() error {
	log.Println("Starting database migrations...")

	// Add all models that need to be migrated here
	models := []interface{}{
		// Add new models here as the application grows
		// &models.User{},
		// &models.Role{},
		// &models.Permission{},
	}

	// Run AutoMigrate for all models
	if err := m.repo.GetDB().AutoMigrate(models...); err != nil {
		log.Printf("Migration failed: %v", err)
		return err
	}

	log.Println("Database migrations completed successfully!")
	return nil
}

// getEnvOrDefault returns environment variable value or default if not set
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getPortFromEnv returns port from environment variable or default if not set/invalid
func getPortFromEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if port, err := strconv.Atoi(value); err == nil {
			return port
		}
	}
	return defaultValue
}

func main() {
	migrator := NewMigrator()
	if err := migrator.RunMigrations(); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}
}
