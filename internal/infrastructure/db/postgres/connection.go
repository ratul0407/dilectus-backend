package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	db "github.com/ratul0407/dilectus-go/internal/infrastructure/db/sqlc"
)

func NewConnection(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

func NewQueries(pool *pgxpool.Pool) *db.Queries {
	return db.New(pool)
}
