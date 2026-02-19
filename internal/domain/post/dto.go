package post

import (
	"time"

	"github.com/dima5513/posts-blog/internal/shared/types"
	"github.com/google/uuid"
)

type PostResponseDto struct {
	Id        uuid.UUID `json:"id"`
	Content   string    `json:"content"`
	AuthorId  uuid.UUID `json:"authorId"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type CreatePostRequestDto struct {
	Content string `json:"content" validate:"required"`
}

type UpdatePostRequestDto struct {
	Content types.Optional[string] `json:"content" swaggertype:"string"`
}
