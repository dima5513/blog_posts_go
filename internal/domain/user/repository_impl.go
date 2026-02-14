package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/dima5513/posts-blog/pkg/database"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type userRepository struct {
	db *database.Database
}

func NewUserRepository(db *database.Database) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, email, username, hashPassword string) (*User, error) {

	query := "INSERT INTO users (email, username, hash_password) VALUES ($1, $2, $3) RETURNING id, email, username, hash_password, created_at, updated_at"

	var user User

	if err := r.db.Pool.QueryRow(ctx, query, email, username, hashPassword).Scan(&user.Id, &user.Email, &user.Username, &user.HashPassword, &user.CreatedAt, &user.UpdatedAt); err != nil {

		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == database.UNIQUE_VIOLATION {
			switch pgErr.ConstraintName {
			case "users_email_unique":
				return nil, ErrEmailAlreadyExist
			case "users_username_unique":
				return nil, ErrUsernameAlreadyExist
			}
		}

		return nil, fmt.Errorf("failed to create user: %w", err)

	}

	return &user, nil
}

func (r *userRepository) GetById(ctx context.Context, id uuid.UUID) (*User, error) {
	query := "SELECT id, email, username, hash_password, created_at, updated_at FROM users WHERE id = $1"

	var user User

	if err := r.db.Pool.QueryRow(ctx, query, id).Scan(&user.Id, &user.Email, &user.Username, &user.HashPassword, &user.CreatedAt, &user.UpdatedAt); err != nil {

		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}

		return nil, err

	}

	return &user, nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*User, error) {

	query := "SELECT id, email, username, hash_password, created_at, updated_at FROM users WHERE email = $1"

	var user User

	if err := r.db.Pool.QueryRow(ctx, query, email).Scan(&user.Id, &user.Email, &user.Username, &user.HashPassword, &user.CreatedAt, &user.UpdatedAt); err != nil {

		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}

		fmt.Println(err)

		return nil, err

	}

	return &user, nil

}
