package domain

import (
	"context"
	"strings"

	"main/internal/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	pool      *pgxpool.Pool
	queries   *db.Queries
	jwtSecret []byte
}

func NewService(pool *pgxpool.Pool, jwtSecret []byte) *Service {
	return &Service{pool: pool, queries: db.New(pool), jwtSecret: jwtSecret}
}

func (s *Service) inTx(ctx context.Context, fn func(q *db.Queries) error) error {
	return s.inTxWith(ctx, pgx.TxOptions{}, fn)
}

func (s *Service) inReadSnapshot(ctx context.Context, fn func(q *db.Queries) error) error {
	return s.inTxWith(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, fn)
}

func (s *Service) inTxWith(ctx context.Context, opts pgx.TxOptions, fn func(q *db.Queries) error) error {
	return pgx.BeginTxFunc(ctx, s.pool, opts, func(tx pgx.Tx) error {
		return fn(s.queries.WithTx(tx))
	})
}

func (s *Service) requireName(name string) error {
	if strings.TrimSpace(name) == "" {
		return ErrInvalidInput.New("name_required", "name is required")
	}
	return nil
}
