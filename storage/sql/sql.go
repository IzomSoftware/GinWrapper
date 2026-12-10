package sql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/IzomSoftware/GinWrapper/configuration"
)

type StorageImplementation interface {
	GetDBPool(config *configuration.SQLConfiguration) (*sql.DB, error)
	Dialect() Dialect
}

type Storage struct {
	pool           *sql.DB
	dialect        Dialect
	CreationSchema string
}

type Dialect int

const (
	DialectUnknown Dialect = iota
	DialectSQLite
	DialectMySQL
)

var ErrInvalidSQLIdentifier = fmt.Errorf("invalid SQL identifier")
var ErrUnsupportedSQLDialect = fmt.Errorf("unsupported SQL dialect")



func New(config *configuration.SQLConfiguration, impl StorageImplementation, creationSchema string) (*Storage, error) {
	pool, err := impl.GetDBPool(config)
	if err != nil {
		return nil, err
	}
	return &Storage{
		pool:           pool,
		dialect:        impl.Dialect(),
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

func (S *Storage) Dialect() Dialect {
	return S.dialect
}

func (S *Storage) QueryFor(sqliteQuery string, mysqlQuery string) string {
	switch S.dialect {
	case DialectMySQL:
		return mysqlQuery
	default:
		return sqliteQuery
	}
}

func (S *Storage) ColumnExists(table string, column string) (bool, error) {
	switch S.dialect {
	case DialectMySQL:
		var present int
		err := S.pool.QueryRow(
			"SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_NAME = ?",
			table, column,
		).Scan(&present)
		return present > 0, err

	case DialectSQLite:
		rows, err := S.pool.Query("PRAGMA table_info(" + table + ")")
		if err != nil {
			return false, err
		}
		defer rows.Close()
		for rows.Next() {
			var cid int
			var name, col string
			var nn, pk int
			var dflt sql.NullString
			if err := rows.Scan(&cid, &name, &col, &nn, &dflt, &pk); err != nil {
				return false, err
			}
			if strings.EqualFold(name, column) {
				return true, nil
			}
		}
		return false, rows.Err()
	default:
		return false, ErrUnsupportedSQLDialect
	}
}

func IsDuplicateError(err string) bool {
	lower := strings.ToLower(err)
	return strings.Contains(lower, "unique constraint failed") || strings.Contains(lower, "duplicate entry")
}
