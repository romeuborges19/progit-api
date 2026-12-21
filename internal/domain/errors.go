package domain

import (
	"errors"
	"fmt"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrInvalidInput = errors.New("invalid input")
	ErrConflict     = errors.New("conflict")
)

func (s *Service) translate(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}

	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}

	switch pgErr.Code {
	case pgerrcode.ForeignKeyViolation:
		return fmt.Errorf("%w: %s", ErrInvalidInput, pgErr.Detail)
	case pgerrcode.CheckViolation:
		return fmt.Errorf("%w: violates %s", ErrInvalidInput, pgErr.ConstraintName)
	case pgerrcode.NumericValueOutOfRange:
		return fmt.Errorf("%w: %s", ErrInvalidInput, pgErr.Message)
	case pgerrcode.UniqueViolation:
		return fmt.Errorf("%w: %s", ErrConflict, pgErr.Detail)
	}
	return err
}
