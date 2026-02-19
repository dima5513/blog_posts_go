package post

import (
	"context"

	"github.com/dima5513/posts-blog/internal/shared/types"
	"github.com/google/uuid"
)

type PostRepository interface {
	Create(ctx context.Context, authorId uuid.UUID, content string) (*Post, error)
	GetById(ctx context.Context, postId uuid.UUID) (*Post, error)
	GetByAuthorId(ctx context.Context, authorId uuid.UUID) ([]Post, error)
	GetAll(ctx context.Context, filters PostFilters) ([]Post, error)
	UpdateById(ctx context.Context, postId uuid.UUID, content types.Optional[string]) (*Post, error)
	DeleteById(ctx context.Context, postId uuid.UUID) error
}
