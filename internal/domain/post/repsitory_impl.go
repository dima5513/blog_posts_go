package post

import (
	"context"
	"fmt"
	"strings"

	"github.com/dima5513/posts-blog/internal/shared/repository"
	"github.com/dima5513/posts-blog/pkg/database"
)

type postRepository struct {
	*repository.Base[Post]
}

func NewPostRepository(db *database.Database) PostRepository {
	base := repository.NewBaseRepository[Post](db, "posts")

	base.Constraints = map[string]error{}

	return &postRepository{Base: base}
}

func (r *postRepository) GetWithFilters(ctx context.Context, filers PostFilters) ([]Post, error) {

	query := fmt.Sprintf("SELECT id, content, author_id, created_at, updated_at FROM %s", r.TableName)

	conditions := []string{}
	args := []any{}

	if filers.AuthorId != nil {
		args = append(args, filers.AuthorId)
		conditions = append(conditions, fmt.Sprintf("author_id = $%d", len(args)))
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")

	}

	return r.QueryMany(ctx, query, args...)
}
