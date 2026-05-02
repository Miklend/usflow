package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func isNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

type txRunner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

