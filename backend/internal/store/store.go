// Package store runs the SQL for TapTrack. Handlers call the store;
// they never write SQL themselves.
package store

import (
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Errors the store returns, so handlers can choose a status code
// without knowing anything about PostgreSQL.
var (
	// ErrNotFound means no row has the given id.
	ErrNotFound = errors.New("store: record not found")
	// ErrDuplicate means a unique rule was broken,
	// for example a name that already exists.
	ErrDuplicate = errors.New("store: duplicate value")
	// ErrInUse means the row cannot be deleted because other rows
	// still point to it (ON DELETE RESTRICT).
	ErrInUse = errors.New("store: record is still in use")
)

// PostgreSQL error codes (SQLSTATE) we turn into the errors above.
// The full list is in the PostgreSQL docs, "Appendix A. Error Codes".
const (
	codeUniqueViolation     = "23505"
	codeRestrictViolation   = "23001"
	codeForeignKeyViolation = "23503"
)

// queryTimeout is the longest one query may run. A slow query is cut
// off instead of holding a pool connection forever.
const queryTimeout = 3 * time.Second

// Store groups the stores for each table.
type Store struct {
	Departments DepartmentStore
}

// New returns a Store that uses pool for every query.
func New(pool *pgxpool.Pool) *Store {
	return &Store{
		Departments: DepartmentStore{pool: pool},
	}
}

// pgCode returns the SQLSTATE code inside err, or "" if err did not
// come from PostgreSQL.
func pgCode(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}
