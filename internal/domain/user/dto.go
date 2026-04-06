package user

import (
	"time"

	"github.com/google/uuid"
)

type UserResponseDto struct {
	Id        uuid.UUID `json:"id" format:"uuid"`
	Email     string    `json:"email"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"createdAt" format:"date-time"`
	UpdatedAt time.Time `json:"updatedAt" format:"date-time"`
}
