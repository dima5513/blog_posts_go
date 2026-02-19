package post

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/dima5513/posts-blog/internal/shared/types"
	"github.com/dima5513/posts-blog/pkg/database"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type postRepository struct {
	db *database.Database
}

func NewPostRepository(db *database.Database) PostRepository {
	return &postRepository{db: db}
}

func (r *postRepository) Create(ctx context.Context, authorId uuid.UUID, content string) (*Post, error) {

	query := "INSERT INTO posts (content, author_id) VALUES ($1, $2) RETURNING id, content, author_id, created_at, updated_at"

	var post Post

	err := r.db.Pool.QueryRow(ctx, query, content, authorId).Scan(&post.Id, &post.Content, &post.AuthorId, &post.CreatedAt, &post.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &post, nil

}

func (r *postRepository) GetById(ctx context.Context, postId uuid.UUID) (*Post, error) {

	query := "SELECT id, content, author_id, created_at, updated_at FROM posts WHERE id = $1"

	var post Post

	err := r.db.Pool.QueryRow(ctx, query, postId).Scan(&post.Id, &post.Content, &post.AuthorId, &post.CreatedAt, &post.UpdatedAt)

	if err != nil {

		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPostNotFound
		}

		return nil, err
	}

	return &post, nil

}

func (r *postRepository) GetByAuthorId(ctx context.Context, authorId uuid.UUID) ([]Post, error) {

	query := "SELECT id, content, author_id, created_at, updated_at FROM posts WHERE author_id = $1"

	var posts []Post

	rows, err := r.db.Pool.Query(ctx, query, authorId)

	if err != nil {
		return nil, err
	}

	for rows.Next() {

		var post Post

		if errscan := rows.Scan(&post.Id, &post.Content, &post.AuthorId, &post.CreatedAt, &post.UpdatedAt); errscan != nil {
			return nil, err
		}

		posts = append(posts, post)

	}

	if rows.Err() != nil {
		return nil, err
	}

	return posts, nil

}

func (r *postRepository) GetAll(ctx context.Context, filters PostFilters) ([]Post, error) {
	query := "SELECT id, content, author_id, created_at, updated_at FROM posts"

	clauses := []string{}
	args := []interface{}{}

	if filters.AuthorId != nil {
		args = append(args, *filters.AuthorId)
		clauses = append(clauses, fmt.Sprintf("author_id = $%d", len(args)))
	}

	if len(clauses) > 0 {
		query += " WHERE " + strings.Join(clauses, " AND ")
	}

	var posts []Post

	rows, err := r.db.Pool.Query(ctx, query, args...)

	if err != nil {
		return nil, err
	}

	for rows.Next() {

		var post Post

		if errscan := rows.Scan(&post.Id, &post.Content, &post.AuthorId, &post.CreatedAt, &post.UpdatedAt); errscan != nil {
			return nil, err
		}

		posts = append(posts, post)

	}

	if rows.Err() != nil {
		return nil, err
	}

	return posts, nil

}

func (r *postRepository) UpdateById(ctx context.Context, postId uuid.UUID, content types.Optional[string]) (*Post, error) {

	clauses := []string{}
	args := []interface{}{}

	if content.Set {
		args = append(args, content.Value)
		clauses = append(clauses, fmt.Sprintf("content = $%d", len(args)))
	}

	args = append(args, postId)

	var post Post

	query := fmt.Sprintf("UPDATE posts SET %s WHERE id = $%d RETURNING id, content, author_id, created_at, updated_at", strings.Join(clauses, ", "), len(args))

	err := r.db.Pool.QueryRow(ctx, query, args...).Scan(&post.Id, &post.Content, &post.AuthorId, &post.CreatedAt, &post.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &post, nil
}

func (r *postRepository) DeleteById(ctx context.Context, postId uuid.UUID) error {
	query := "DELETE FROM posts WHERE id = $1"

	ct, err := r.db.Pool.Exec(ctx, query, postId)

	if err != nil {
		return err
	}

	if ct.RowsAffected() == 0 {
		return ErrPostNotFound
	}

	return nil
}
