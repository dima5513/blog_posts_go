package user

import (
	"context"
)

type UserService interface {
	GetById(ctx context.Context, userId string) (*User, error)
}
