package post

import (
	"context"

	"github.com/dima5513/posts-blog/internal/shared/types"
	"github.com/google/uuid"
)

type postService struct {
	postRepository PostRepository
}

func NewPostService(postRepository PostRepository) PostService {
	return &postService{postRepository: postRepository}
}

func (s *postService) Create(ctx context.Context, authorId uuid.UUID, content string) (*Post, error) {
	return s.postRepository.Create(ctx, authorId, content)
}

func (s *postService) GetById(ctx context.Context, postId uuid.UUID) (*Post, error) {
	return s.postRepository.GetById(ctx, postId)
}

func (s *postService) GetByAuthorId(ctx context.Context, authorId uuid.UUID) ([]Post, error) {
	return s.postRepository.GetByAuthorId(ctx, authorId)
}

func (s *postService) GetAll(ctx context.Context, filters PostFilters) ([]Post, error) {
	return s.postRepository.GetAll(ctx, filters)
}

func (s *postService) UpdateById(ctx context.Context, postId uuid.UUID, content types.Optional[string]) (*Post, error) {
	return s.postRepository.UpdateById(ctx, postId, content)
}

func (s *postService) DeleteById(ctx context.Context, postId uuid.UUID) error {
	return s.postRepository.DeleteById(ctx, postId)
}
