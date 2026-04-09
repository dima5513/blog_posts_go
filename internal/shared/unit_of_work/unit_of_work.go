package unit_of_work

import (
	"context"
	"github.com/dima5513/posts-blog/pkg/database"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UnitOfWork struct {
	pool *pgxpool.Pool
	tx   pgx.Tx
}

func NewUnitOfWork(pool *pgxpool.Pool) *UnitOfWork {
	return &UnitOfWork{

		pool: pool,
	}
}

func (u *UnitOfWork) Do(ctx context.Context, fn func(context.Context) error) error {

	tx, err := u.pool.Begin(ctx)

	if err != nil {
		return err
	}

	defer tx.Rollback(ctx)

	u.tx = tx

	ctxWithTx := database.PutTxToContext(ctx, tx)

	if err := fn(ctxWithTx); err != nil {
		return err
	}

	return nil
}

func (u *UnitOfWork) Commit(ctx context.Context) error {
	return u.tx.Commit(ctx)
}
