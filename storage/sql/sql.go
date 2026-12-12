package sql

import (
	"context"
	"database/sql"
	"strings"

	"github.com/IzomSoftware/GinWrapper/configuration"
)

type StorageImplementation interface {
	GetDBPool(config *configuration.SQLConfiguration) (*sql.DB, error)
}

type Storage struct {
	pool           *sql.DB
	CreationSchema string
}

func New(config *configuration.SQLConfiguration, impl StorageImplementation, creationSchema string) (*Storage, error) {
	pool, err := impl.GetDBPool(config)
	if err != nil {
		return nil, err
	}
	return &Storage{
		pool:           pool,
		CreationSchema: creationSchema,
	}, nil
}

func (S *Storage) SetupTables() error {
	_, err := S.pool.Exec(S.CreationSchema)
	return err
}

func (S *Storage) Ping() error {
	return S.pool.Ping()
}
func (S *Storage) PingContext(ctx context.Context) error {
	return S.pool.PingContext(ctx)
}
func (S *Storage) Close() error {
	return S.pool.Close()
}

func (S *Storage) ExecuteUpdate(query string, args ...any) error {
	_, err := S.pool.Exec(query, args...)
	return err
}

func (S *Storage) ExecuteUpdateContext(ctx context.Context, query string, args ...any) error {
	_, err := S.pool.ExecContext(ctx, query, args...)
	return err
}

func (S *Storage) QueryRow(query string, args ...any) *sql.Row {
	return S.pool.QueryRow(query, args...)
}
func (S *Storage) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return S.pool.QueryRowContext(ctx, query, args...)
}
func (S *Storage) Query(query string, args ...any) (*sql.Rows, error) {
	return S.pool.Query(query, args...)
}

func (S *Storage) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return S.pool.QueryContext(ctx, query, args...)
}

func (S *Storage) Transaction(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := S.pool.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func IsDuplicateError(err string) bool {
	lower := strings.ToLower(err)
	return strings.Contains(lower, "unique constraint") || strings.Contains(lower, "duplicate")
}
