package db

import (
	"context"

	"kheun-Lift-backend-go/services/api/internal/domain/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type transactionKey struct{}

type Transactor struct {
	pool *pgxpool.Pool
}

var _ repository.Transactor = (*Transactor)(nil)

func NewTransactor(pool *pgxpool.Pool) *Transactor {
	return &Transactor{pool: pool}
}

func (transactor *Transactor) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return pgx.BeginTxFunc(ctx, transactor.pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(transaction pgx.Tx) error {
		return fn(context.WithValue(ctx, transactionKey{}, transaction))
	})
}
