package db

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SQLExecer is satisfied by both *pgxpool.Pool and pgx.Tx.
type SQLExecer interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, arguments ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, arguments ...any) pgx.Row
	SendBatch(ctx context.Context, batch *pgx.Batch) pgx.BatchResults
}

// Executor returns the transaction stored in ctx by Transactor, or the pool when there is none.
func Executor(ctx context.Context, pool *pgxpool.Pool) SQLExecer {
	if transaction, ok := ctx.Value(transactionKey{}).(pgx.Tx); ok {
		return transaction
	}
	return pool
}

// QueryOne reads the first row into T, or fails with pgx.ErrNoRows. The columns must be in the order of T's fields.
func QueryOne[T any](ctx context.Context, pool *pgxpool.Pool, sql string, arguments ...any) (T, error) {
	rows, _ := Executor(ctx, pool).Query(ctx, sql, arguments...) // CollectOneRow returns this error too
	return pgx.CollectOneRow(rows, pgx.RowToStructByPos[T])
}
