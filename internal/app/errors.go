package app

import (
	"errors"
	"fmt"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Kind string

const (
	ErrNotFound     Kind = "not found"
	ErrInvalidInput Kind = "invalid input"
	ErrConflict     Kind = "conflict"
	ErrUnauthorized Kind = "unauthorized"
	ErrTooLarge     Kind = "too large"
)

func (k Kind) Error() string {
	return string(k)
}

func (k Kind) New(code, format string, args ...any) *Error {
	return &Error{Kind: k, Code: code, Message: fmt.Sprintf(format, args...)}
}

type Error struct {
	Kind    Kind
	Code    string
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s", e.Kind, e.Message)
}

func (e *Error) Unwrap() error {
	return e.Kind
}

func (b *base) translate(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return b.notFound()
	}

	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}

	switch pgErr.Code {
	case pgerrcode.ForeignKeyViolation:
		return ErrInvalidInput.New("invalid_reference", "a referenced resource does not exist")
	case pgerrcode.CheckViolation:
		return ErrInvalidInput.New("check_violation", "a value is outside the allowed range")
	case pgerrcode.NumericValueOutOfRange:
		return ErrInvalidInput.New("value_out_of_range", "a numeric value is too large")
	case pgerrcode.StringDataRightTruncationDataException:
		return ErrInvalidInput.New("value_too_long", "a text value is too long")
	case pgerrcode.UniqueViolation:
		return ErrConflict.New("already_exists", "resource already exists")
	}
	return err
}

func (b *base) notFound() error {
	return ErrNotFound.New("not_found", "resource not found")
}

func (b *base) workoutExerciseMismatch(workoutExerciseID int32) error {
	return ErrInvalidInput.New("workout_exercise_mismatch", "workout exercise %d does not belong to this workout", workoutExerciseID)
}
