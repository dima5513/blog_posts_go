package user

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	Id           uuid.UUID `db:"id"`
	Username     string    `db:"username"`
	Email        string    `db:"email"`
	HashPassword string    `db:"hash_password"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}

type CreateUserFields struct {
	Username     string
	Email        string
	HashPassword string
}

func (c CreateUserFields) InsertColumns() ([]string, []any) {
	return []string{"username", "email", "hash_password"}, []any{c.Username, c.Email, c.HashPassword}
}
