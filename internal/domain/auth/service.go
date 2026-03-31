package auth

import (
	"context"

	"github.com/dima5513/posts-blog/internal/domain/user"
)

type AuthService interface {
	Login(ctx context.Context, email, password string) (map[string]string, error)
	Register(ctx context.Context, email, username, password string) (*user.User, error)
	RefreshToken(ctx context.Context, userId, email, username string) (map[string]string, error)
}
