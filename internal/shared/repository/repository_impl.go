package repository

import (
	"context"
	"errors"
	"fmt"
	"github.com/dima5513/posts-blog/internal/shared/types"
	"github.com/dima5513/posts-blog/pkg/database"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"strings"
)

type Base[T any] struct {
	TableName   string
	DB          database.Querier
	Constraints map[string]error
}

func NewBaseRepository[T any](db database.Querier, tableName string) *Base[T] {
	return &Base[T]{
		DB:        db,
		TableName: tableName,
	}
}

func (b *Base[T]) GetMany(ctx context.Context) ([]T, error) {
	query := fmt.Sprintf("SELECT * FROM %s", b.TableName)

	return b.QueryMany(ctx, query)
}

func (b *Base[T]) GetManyPaginated(ctx context.Context, paginatedParams *types.PaginatedParams) (*types.PaginatedItemsResult[T], error) {

	query := fmt.Sprintf("SELECT * from %s", b.TableName)

	args := []any{}

	if paginatedParams != nil {
		args = append(args, paginatedParams.Limit, paginatedParams.Offset)
		query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(args)-1, len(args))
	}

	entities, err := b.QueryMany(ctx, query, args...)

	if err != nil {
		return nil, err
	}

	db := database.GetQuerierFromContext(ctx, b.DB)

	totalCountQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s", b.TableName)

	rows, err := db.Query(ctx, totalCountQuery)
	if err != nil {
		return nil, err
	}

	total, err := pgx.CollectOneRow(rows, pgx.RowTo[int])
	if err != nil {
		return nil, err
	}

	return &types.PaginatedItemsResult[T]{
		Items: entities,
		Total: total,
	}, nil
}

func (b *Base[T]) GetById(ctx context.Context, id uuid.UUID) (*T, error) {
	query := fmt.Sprintf("SELECT * FROM %s WHERE id = $1", b.TableName)
	return b.QueryOne(ctx, query, id)
}

func (b *Base[T]) DeleteById(ctx context.Context, id uuid.UUID) error {

	db := database.GetQuerierFromContext(ctx, b.DB)

	query := fmt.Sprintf("DELETE FROM %s WHERE id = $1", b.TableName)

	commandTag, err := db.Exec(ctx, query, id)

	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return ErrNotFoundEntity
	}

	return nil
}

func (b *Base[T]) Create(ctx context.Context, fields Insertable) (*T, error) {

	columns, values := fields.InsertColumns()

	placeholders := make([]string, len(values))
	for i := range values {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
	}

	query := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s) RETURNING *",
		b.TableName,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "),
	)
	return b.QueryOne(ctx, query, values...)
}

func (b *Base[T]) UpdateById(ctx context.Context, id uuid.UUID, fields Updatable) (*T, error) {

	columns, values := fields.UpdateColumns()

	args := []interface{}{}
	clauses := []string{}

	for i := range columns {
		args = append(args, values[i])
		clauses = append(clauses, fmt.Sprintf("%s = $%d", columns[i], len(args)))
	}

	args = append(args, id)

	query := fmt.Sprintf("UPDATE %s SET %s WHERE id = $%d RETURNING *", b.TableName, strings.Join(clauses, ", "), len(args))

	return b.QueryOne(ctx, query, args...)
}

func (b *Base[T]) QueryOne(ctx context.Context, query string, args ...any) (*T, error) {

	db := database.GetQuerierFromContext(ctx, b.DB)

	rows, err := db.Query(ctx, query, args...)

	if err != nil {
		return nil, b.mapConstraintError(err)
	}

	result, err := pgx.CollectOneRow(rows, pgx.RowToAddrOfStructByName[T])

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFoundEntity
		}

		return nil, b.mapConstraintError(err)
	}
	return result, nil
}

func (b *Base[T]) QueryMany(ctx context.Context, query string, args ...any) ([]T, error) {

	db := database.GetQuerierFromContext(ctx, b.DB)

	rows, err := db.Query(ctx, query, args...)

	if err != nil {
		return nil, err
	}

	return pgx.CollectRows[T](rows, pgx.RowToStructByName[T])
}

func (b *Base[T]) mapConstraintError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.ConstraintName != "" {
		if domainErr, ok := b.Constraints[pgErr.ConstraintName]; ok {
			return domainErr
		}
		return ErrConstraintViolation{Constraint: pgErr.ConstraintName}
	}
	return err
}
