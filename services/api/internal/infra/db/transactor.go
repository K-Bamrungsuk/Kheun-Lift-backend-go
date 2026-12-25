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
	transaction, err := transactor.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return err
	}
	defer transaction.Rollback(ctx)

	if err := fn(context.WithValue(ctx, transactionKey{}, transaction)); err != nil {
		return err
	}
	return transaction.Commit(ctx)
}
