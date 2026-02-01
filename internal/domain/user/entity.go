package user

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	Id           uuid.UUID
	Username     string
	Email        string
	HashPassword string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
