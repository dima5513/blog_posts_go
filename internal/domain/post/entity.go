package post

import (
	"time"

	"github.com/dima5513/posts-blog/internal/shared/types"
	"github.com/google/uuid"
)

type Post struct {
	Id        uuid.UUID `db:"id"`
	Content   string    `db:"content"`
	AuthorId  uuid.UUID `db:"author_id"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

type CreatePostFields struct {
	Content  string
	AuthorId uuid.UUID
}

func (c CreatePostFields) InsertColumns() ([]string, []any) {
	return []string{"content", "author_id"}, []any{c.Content, c.AuthorId}
}

type UpdatePostFields struct {
	Content types.Optional[string]
}

func (u UpdatePostFields) UpdateColumns() ([]string, []any) {
	var columns []string
	var values []any

	if u.Content.Set {
		columns = append(columns, "content")
		values = append(values, u.Content.Value)
	}

	return columns, values
}
