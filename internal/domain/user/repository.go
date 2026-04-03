package user

import (
	"context"

	"github.com/dima5513/posts-blog/internal/shared/repository"
)

type UserRepository interface {
	repository.BaseRepository[User]
	GetByEmail(ctx context.Context, email string) (*User, error)
}
