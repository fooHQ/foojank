// Package sqlkv stores one payload per id in a caller-named SQLite table.
package sqlkv

import (
	"context"
	"database/sql"
	"errors"
)

// ErrNotFound is returned by Get when the id is absent.
var ErrNotFound = errors.New("sqlkv: not found")

// ErrNotInserted is returned by Insert when the id was already present.
var ErrNotInserted = errors.New("sqlkv: row was not inserted")

// Tx is the subset of *sql.DB and *sql.Tx used by Store.
type Tx interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// Record is one row.
type Record struct {
	ID      string
	Payload []byte
}

// Store is a table of one payload per id.
type Store struct {
	table string
}

// Open creates the named table when it is missing.
func Open(ctx context.Context, db *sql.DB, table string) (*Store, error) {
	if db == nil {
		return nil, errors.New("sqlkv: nil database")
	}

	query := "CREATE TABLE IF NOT EXISTS " + table + " (" +
		"id TEXT PRIMARY KEY, " +
		"payload BLOB NOT NULL)"
	_, err := db.ExecContext(ctx, query)
	if err != nil {
		return nil, err
	}
	return &Store{
		table: table,
	}, nil
}

// Insert adds the id. A nil payload is stored as an empty blob.
// ErrNotInserted is returned when no row was inserted.
func (s *Store) Insert(ctx context.Context, tx Tx, id string, payload []byte) error {
	if payload == nil {
		payload = []byte{}
	}
	query := "INSERT INTO " + s.table + " (id, payload) VALUES (?, ?) ON CONFLICT(id) DO NOTHING"
	result, err := tx.ExecContext(ctx, query, id, payload)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n < 1 {
		return ErrNotInserted
	}
	return nil
}

// Get returns the payload stored for id.
func (s *Store) Get(ctx context.Context, tx Tx, id string) ([]byte, error) {
	query := "SELECT payload FROM " + s.table + " WHERE id = ?"
	var payload []byte
	err := tx.QueryRowContext(ctx, query, id).Scan(&payload)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if payload == nil {
		payload = []byte{}
	}
	return payload, nil
}

// List returns every row in id order.
func (s *Store) List(ctx context.Context, tx Tx) ([]Record, error) {
	query := "SELECT id, payload FROM " + s.table + " ORDER BY id"
	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []Record
	for rows.Next() {
		var record Record
		err := rows.Scan(&record.ID, &record.Payload)
		if err != nil {
			return nil, err
		}
		if record.Payload == nil {
			record.Payload = []byte{}
		}
		records = append(records, record)
	}
	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return records, nil
}

// Delete removes the id. A missing id is success.
func (s *Store) Delete(ctx context.Context, tx Tx, id string) error {
	query := "DELETE FROM " + s.table + " WHERE id = ?"
	_, err := tx.ExecContext(ctx, query, id)
	return err
}
