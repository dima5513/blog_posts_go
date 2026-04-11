package post

import (
	"context"

	"github.com/dima5513/posts-blog/internal/shared/types"
	"github.com/google/uuid"
)

type PostService interface {
	Create(ctx context.Context, authorId uuid.UUID, content string) (*Post, error)
	GetById(ctx context.Context, postId uuid.UUID) (*Post, error)
	GetManyPaginated(ctx context.Context, params *types.PaginatedParams) (*types.PaginatedItemsResult[Post], error)
	UpdateById(ctx context.Context, postId uuid.UUID, content types.Optional[string]) (*Post, error)
	DeleteById(ctx context.Context, postId uuid.UUID) error
	GetOwnerById(ctx context.Context, id uuid.UUID) (uuid.UUID, error)
}
