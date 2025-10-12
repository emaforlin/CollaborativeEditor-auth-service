package models

import (
	"time"
)

type User struct {
	ID           string `gorm:"primarykey"`
	Email        string `gorm:"unique"`
	Name         string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
