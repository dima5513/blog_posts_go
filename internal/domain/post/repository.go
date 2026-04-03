package post

import (
	"context"

	"github.com/dima5513/posts-blog/internal/shared/repository"
)

type PostRepository interface {
	repository.BaseRepository[Post]
	GetWithFilters(ctx context.Context, filers PostFilters) ([]Post, error)
}
