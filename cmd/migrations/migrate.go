package main

import (
	"log"

	"github.com/emaforlin/ce-auth-service/models"
	"github.com/emaforlin/ce-auth-service/repository"
	"github.com/emaforlin/ce-auth-service/utils"
)

// Migrator handles database migrations using GORM AutoMigrate
type Migrator struct {
	repo *repository.PostgresRepositoryImpl
}

// NewMigrator creates a new migrator instance
func NewMigrator() *Migrator {
	// Get database connection parameters from environment variables
	user := utils.GetEnvOrDefault("DB_USER", "postgres")
	pass := utils.GetEnvOrDefault("DB_PASSWORD", "password")
	host := utils.GetEnvOrDefault("DB_HOST", "localhost")
	port := utils.GetPortFromEnv("DB_PORT", 5432)
	dbname := utils.GetEnvOrDefault("DB_NAME", "auth_service")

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
		&models.User{},
	}

	// Run AutoMigrate for all models
	if err := m.repo.GetDB().AutoMigrate(models...); err != nil {
		log.Printf("Migration failed: %v", err)
		return err
	}

	log.Println("Database migrations completed successfully!")
	return nil
}

func main() {
	migrator := NewMigrator()
	if err := migrator.RunMigrations(); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}
}
