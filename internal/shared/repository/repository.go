package repository

import (
	"context"

	"github.com/dima5513/posts-blog/internal/shared/types"
	"github.com/google/uuid"
)

type BaseRepository[T any] interface {
	GetMany(ctx context.Context) ([]T, error)
	GetById(ctx context.Context, id uuid.UUID) (*T, error)
	DeleteById(ctx context.Context, id uuid.UUID) error
	Create(ctx context.Context, fields Insertable) (*T, error)
	UpdateById(ctx context.Context, id uuid.UUID, fields Updatable) (*T, error)
	GetManyPaginated(ctx context.Context, paginatedParams *types.PaginatedParams) (*types.PaginatedItemsResult[T], error)
}

type Insertable interface {
	InsertColumns() ([]string, []any)
}

type Updatable interface {
	UpdateColumns() ([]string, []any)
}
