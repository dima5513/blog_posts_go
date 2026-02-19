package post

import (
	"time"

	"github.com/google/uuid"
)

type Post struct {
	Id        uuid.UUID
	Content   string
	AuthorId  uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
}
