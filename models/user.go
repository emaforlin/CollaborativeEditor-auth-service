package models

import (
	"time"
)

type User struct {
	ID           string `sql:"type:uuid;primary_key;default:uuid_generate_v4()"`
	Email        string `gorm:"unique"`
	Name         string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
