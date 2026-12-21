package domain

import (
	"context"
	"strings"

	"main/internal/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	pool      *pgxpool.Pool
	queries   *db.Queries
	jwtSecret []byte
	dummyHash []byte
}

func NewService(pool *pgxpool.Pool, jwtSecret []byte) (*Service, error) {
	dummyHash, err := bcrypt.GenerateFromPassword([]byte("dummy password for unknown users"), passwordHashCost)
	if err != nil {
		return nil, err
	}
	return &Service{pool: pool, queries: db.New(pool), jwtSecret: jwtSecret, dummyHash: dummyHash}, nil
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

func (s *Service) requireName(name *string) error {
	*name = strings.TrimSpace(*name)
	if *name == "" {
		return ErrInvalidInput.New("name_required", "name is required")
	}
	return nil
}

type childrenByParent[V any] map[int32][]V

func (c childrenByParent[V]) of(parentID int32) []V {
	if children := c[parentID]; children != nil {
		return children
	}
	return []V{}
}
