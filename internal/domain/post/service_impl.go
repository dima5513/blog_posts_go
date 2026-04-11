package post

import (
	"context"
	"errors"

	"github.com/dima5513/posts-blog/internal/shared/repository"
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

	return s.postRepository.Create(ctx, CreatePostFields{
		Content:  content,
		AuthorId: authorId,
	})

}

func (s *postService) GetById(ctx context.Context, postId uuid.UUID) (*Post, error) {
	post, err := s.postRepository.GetById(ctx, postId)

	if err != nil {
		if errors.Is(err, repository.ErrNotFoundEntity) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return post, nil
}

func (s *postService) GetManyPaginated(ctx context.Context, paginatedParams *types.PaginatedParams) (*types.PaginatedItemsResult[Post], error) {
	return s.postRepository.GetManyPaginated(ctx, paginatedParams)
}

//func (s *postService) GetManyPaginated(ctx context.Context, filters PostFilters) ([]Post, error) {
//	return s.postRepository.GetManyPaginated(ctx, )
//}

func (s *postService) UpdateById(ctx context.Context, postId uuid.UUID, content types.Optional[string]) (*Post, error) {
	post, err := s.postRepository.UpdateById(
		ctx,
		postId,
		UpdatePostFields{
			Content: content,
		},
	)

	if err != nil {
		if errors.Is(err, repository.ErrNotFoundEntity) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return post, nil
}

func (s *postService) DeleteById(ctx context.Context, postId uuid.UUID) error {
	err := s.postRepository.DeleteById(ctx, postId)

	if err != nil {
		if errors.Is(err, repository.ErrNotFoundEntity) {
			return ErrNotFound
		}
		return err
	}
	return nil
}

func (s *postService) GetOwnerById(ctx context.Context, postId uuid.UUID) (uuid.UUID, error) {
	post, err := s.postRepository.GetById(ctx, postId)

	if err != nil {
		if errors.Is(err, repository.ErrNotFoundEntity) {
			return uuid.Nil, ErrNotFound
		}
		return uuid.Nil, err
	}

	return post.AuthorId, nil
}
