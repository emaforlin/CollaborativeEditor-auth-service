package models

import (
	"time"
)

type User struct {
	ID           string `gorm:"primarykey;type:uuid;default:uuid_generate_v4()"`
	Email        string `gorm:"unique;not_null"`
	Name         string `gorm:"not_null"`
	PasswordHash string `gorm:"not_null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
