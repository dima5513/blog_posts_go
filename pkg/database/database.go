package database

import (
	"context"
	"fmt"
	"sync"

	"github.com/dima5513/posts-blog/internal/shared/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Database struct {
	Pool *pgxpool.Pool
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
		}

		instance = &Database{Pool: pool}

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
