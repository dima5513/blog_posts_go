package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/dima5513/posts-blog/internal/shared/repository"
	"github.com/dima5513/posts-blog/pkg/database"
)

type userRepository struct {
	*repository.Base[User]
}

func NewUserRepository(db *database.Database) UserRepository {
	base := repository.NewBaseRepository[User](db, "users")

	base.Constraints = map[string]error{
		"users_email_unique":    ErrEmailAlreadyExist,
		"users_username_unique": ErrUsernameAlreadyExist,
	}

	return &userRepository{
		Base: base,
	}
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*User, error) {

	query := fmt.Sprintf("SELECT * FROM %s WHERE email = $1", r.TableName)

	user, err := r.QueryOne(ctx, query, email)

	if errors.Is(err, repository.ErrNotFoundEntity) {
		return nil, ErrNotFound
	}

	return user, err
}
