package models

import (
	"time"
)

type User struct {
	ID           string `gorm:"primarykey;type:uuid;default:uuid_generate_v4()"`
	Email        string `gorm:"unique"`
	Name         string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
