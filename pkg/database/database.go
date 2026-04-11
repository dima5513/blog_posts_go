package database

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/dima5513/posts-blog/internal/shared/config"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Database struct {
	Pool *pgxpool.Pool
}

type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type TransactionManager interface {
	Do(context.Context, func(context.Context) error) error
}

type txKey struct{}

func PutTxToContext(ctx context.Context, tx Querier) context.Context {
	return context.WithValue(ctx, txKey{}, tx)
}

func GetQuerierFromContext(ctx context.Context, fallback Querier) Querier {
	if val, ok := ctx.Value(txKey{}).(Querier); ok {
		return val
	}
	return fallback
}

var (
	instance *Database
	once     sync.Once
)

func InitDB() error {
	var err error
	once.Do(func() {

		pool, poolError := pgxpool.New(context.Background(), getDatabaseConnectionString())
		if poolError != nil {
			err = poolError
			return
		}

		pingErr := pool.Ping(context.Background())
		if pingErr != nil {
			err = pingErr
			return
		}

		instance = &Database{Pool: pool}

		slog.Info("connection to database is successful",
			"host", config.EnvConfig.Database.PostgresHost,
			"port", config.EnvConfig.Database.PostgresPort,
		)

	})
	return err
}

func GetDatabase() *Database {
	return instance
}

func Close() {
	if instance.Pool != nil {
		instance.Pool.Close()
	}
}

func getDatabaseConnectionString() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s",
		config.EnvConfig.Database.PostgresUser,
		config.EnvConfig.Database.PostgresPassword,
		config.EnvConfig.Database.PostgresHost,
		config.EnvConfig.Database.PostgresPort,
		config.EnvConfig.Database.PostgresDatabase)
}
