package post

import (
	"time"

	"github.com/dima5513/posts-blog/internal/shared/types"
	"github.com/google/uuid"
)

type PostResponseDto struct {
	Id        uuid.UUID `json:"id" format:"uuid"`
	Content   string    `json:"content"`
	AuthorId  uuid.UUID `json:"authorId" format:"uuid"`
	CreatedAt time.Time `json:"createdAt" format:"date-time"`
	UpdatedAt time.Time `json:"updatedAt" format:"date-time"`
}

type CreatePostRequestDto struct {
	Content string `json:"content" validate:"required"`
}

type UpdatePostRequestDto struct {
	Content types.Optional[string] `json:"content" swaggertype:"string"`
}

type PaginatedPostsResponse struct {
	Items []PostResponseDto `json:"items"`
	Total int               `json:"total"`
}
