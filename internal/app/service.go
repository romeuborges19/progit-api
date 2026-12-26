package app

import (
	"context"
	"strings"

	"main/internal/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	JWTSecret []byte
}

type Services struct {
	Auth    *AuthService
	Catalog *CatalogService
	Logbook *LogbookService
	Plan    *PlanService
}

func New(pool *pgxpool.Pool, config Config) (Services, error) {
	shared := base{pool: pool, queries: db.New(pool), config: config}
	auth, err := newAuthService(shared)
	if err != nil {
		return Services{}, err
	}
	return Services{
		Auth:    auth,
		Catalog: &CatalogService{base: shared},
		Logbook: &LogbookService{base: shared},
		Plan:    &PlanService{base: shared},
	}, nil
}

type base struct {
	pool    *pgxpool.Pool
	queries *db.Queries
	config  Config
}

func (b *base) inTx(ctx context.Context, fn func(q *db.Queries) error) error {
	return b.inTxWith(ctx, pgx.TxOptions{}, fn)
}

func (b *base) inReadSnapshot(ctx context.Context, fn func(q *db.Queries) error) error {
	return b.inTxWith(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, fn)
}

func (b *base) inTxWith(ctx context.Context, opts pgx.TxOptions, fn func(q *db.Queries) error) error {
	return pgx.BeginTxFunc(ctx, b.pool, opts, func(tx pgx.Tx) error {
		return fn(b.queries.WithTx(tx))
	})
}

func (b *base) requireName(name *string) error {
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
