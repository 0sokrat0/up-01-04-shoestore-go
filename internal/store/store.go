// Package store implements access to the ShoeStore database: users,
// products and orders, together with the validation of user input.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	_ "github.com/microsoft/go-mssqldb" // Registers the "sqlserver" driver.
)

// DefaultDSN is the connection string of the local SQL Server container
// used for the practical work.
const DefaultDSN = "sqlserver://sa:UpLab2026%21x@127.0.0.1:1433?database=ShoeStore&TrustServerCertificate=true"

// InputError describes a mistake made by the user. Its text is meant to be
// shown as is, so it says what is wrong and how to fix it.
type InputError struct {
	Msg string
}

func (e *InputError) Error() string { return e.Msg }

func inputErrorf(format string, args ...any) error {
	return &InputError{Msg: fmt.Sprintf(format, args...)}
}

// AsInputError reports whether err is an InputError and returns it.
func AsInputError(err error) (*InputError, bool) {
	var inputErr *InputError
	ok := errors.As(err, &inputErr)
	return inputErr, ok
}

// Store provides operations on the ShoeStore database.
type Store struct {
	db *sql.DB
}

// Open connects to the database described by dsn and checks the connection.
func Open(ctx context.Context, dsn string) (*Store, error) {
	db, err := sql.Open("sqlserver", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	return &Store{db: db}, nil
}

// Close releases the connections to the database.
func (s *Store) Close() error { return s.db.Close() }

// inTx runs fn in a transaction and commits it if fn succeeds.
func (s *Store) inTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}
