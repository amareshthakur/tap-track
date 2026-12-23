package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Department is one row of the departments table.
type Department struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// DepartmentStore runs the SQL for the departments table.
type DepartmentStore struct {
	pool *pgxpool.Pool
}

// Insert adds a department and returns it with the values the database
// filled in (id, created_at, updated_at).
// It returns ErrDuplicate if the name already exists, ignoring case.
func (s DepartmentStore) Insert(ctx context.Context, name string) (Department, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	const query = `
	INSERT INTO departments (name)
	VALUES ($1)
	RETURNING id,name,created_at,updated_at`

	var d Department
	err := s.pool.QueryRow(ctx, query, name).
		Scan(&d.ID, &d.Name, &d.CreatedAt, &d.UpdatedAt)

	if err != nil {
		if pgCode(err) == codeUniqueViolation {
			return Department{}, ErrDuplicate
		}
		return Department{}, fmt.Errorf("insert department: %w", err)
	}
	return d, nil
}

// List returns every department, oldest first.
// uuidv7 ids start with the creation time, so ORDER BY id is creation
// order.
func (s DepartmentStore) List(ctx context.Context) ([]Department, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	const query = `
	SELECT id,name,created_at,updated_at
	FROM departments
	ORDER BY id`
	rows, err := s.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list departments: %w", err)
	}
	defer rows.Close()
	// Start with an empty slice, not nil, so the JSON is [] and not
	// null.
	departments := []Department{}
	for rows.Next() {
		var d Department
		if err := rows.Scan(&d.ID, &d.Name, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan department: %w", err)
		}
		departments = append(departments, d)
	}
	// rows.Next stops on the last row and also on an error.
	// rows.Err tells us which one it was.
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list departments: %w", err)
	}
	return departments, nil
}

// Get returns the department with the given id, or ErrNotFound.
func (s DepartmentStore) Get(ctx context.Context, id string) (Department, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	const query = `
	SELECT id,name,created_at,updated_at
	FROM departments
	WHERE id = $1`

	var d Department
	err := s.pool.QueryRow(ctx, query, id).Scan(&d.ID, &d.Name, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Department{}, ErrNotFound
		}
		return Department{}, fmt.Errorf("get department: %w", err)
	}
	return d, nil
}

// Update saves d.Name for the department with id d.ID and returns the
// saved row. It returns ErrNotFound or ErrDuplicate.
func (s DepartmentStore) Update(ctx context.Context, d Department) (Department, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	const query = `
	UPDATE departments
	SET name = $2, updated_at = now()
	WHERE id = $1
	RETURNING id,name,created_at,updated_at`

	var out Department
	err := s.pool.QueryRow(ctx, query, d.ID, d.Name).Scan(&out.ID, &out.Name, &out.CreatedAt, &out.UpdatedAt)
	if err != nil {
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return Department{}, ErrNotFound
		case pgCode(err) == codeUniqueViolation:
			return Department{}, ErrDuplicate
		default:
			return Department{}, fmt.Errorf("update department: %w", err)
		}
	}
	return out, nil
}

// Delete removes the department with the given id.
// It returns ErrNotFound, or ErrInUse if programs or teachers still belong to it.
func (s DepartmentStore) Delete(ctx context.Context, id string) error {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	const query = `DELETE FROM departments WHERE id = $1`

	tag, err := s.pool.Exec(ctx, query, id)
	if err != nil {
		switch pgCode(err) {
		case codeRestrictViolation, codeForeignKeyViolation:
			return ErrInUse
		default:
			return fmt.Errorf("delete department: %w", err)
		}
	}
	// DELETE of an id that does not exist is not an SQL error.
	// It just deletes 0 rows, so we check the count.
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
