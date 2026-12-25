// Package sqlqueue is a named SQLite queue of opaque blobs.
// A key is one list inside that queue. Discarding a row sets deleted.
package sqlqueue

import (
	"context"
	"database/sql"
	"errors"
)

// Tx is the subset of *sql.DB and *sql.Tx used by Queue.
type Tx interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// Queue is one named list of values, partitioned by key.
type Queue struct {
	name string
}

// Open creates the shared queue table when it is missing and binds name to it.
func Open(ctx context.Context, db *sql.DB, name string) (*Queue, error) {
	if db == nil {
		return nil, errors.New("sqlqueue: nil database")
	}
	if name == "" {
		return nil, errors.New("sqlqueue: empty queue name")
	}

	_, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS queue_item (
			id    INTEGER PRIMARY KEY AUTOINCREMENT,
			name  TEXT    NOT NULL,
			key   TEXT    NOT NULL,
			value BLOB    NOT NULL,
			deleted INTEGER NOT NULL DEFAULT 0
		)`)
	if err != nil {
		return nil, err
	}
	_, err = db.ExecContext(ctx, `
		CREATE INDEX IF NOT EXISTS queue_item_pending
		ON queue_item(name, key, id) WHERE deleted = 0`)
	if err != nil {
		return nil, err
	}
	return &Queue{name: name}, nil
}

// Push appends one value. A nil value is stored as an empty blob.
func (q *Queue) Push(ctx context.Context, tx Tx, key string, value []byte) error {
	if value == nil {
		value = []byte{}
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO queue_item (name, key, value, deleted)
		VALUES (?, ?, ?, 0)`,
		q.name, key, value)
	return err
}

// Peek returns at most n values for key that are not deleted, oldest first.
// A missing key or n less than 1 yields an empty slice.
func (q *Queue) Peek(ctx context.Context, tx Tx, key string, n int) ([][]byte, error) {
	if n < 1 {
		return nil, nil
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT value FROM queue_item
		WHERE name = ? AND key = ? AND deleted = 0
		ORDER BY id
		LIMIT ?`,
		q.name, key, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var values [][]byte
	for rows.Next() {
		var value []byte
		err := rows.Scan(&value)
		if err != nil {
			return nil, err
		}
		if value == nil {
			value = []byte{}
		}
		values = append(values, value)
	}
	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return values, nil
}

// Discard sets deleted on the oldest n values for key. A short list marks what is there.
func (q *Queue) Discard(ctx context.Context, tx Tx, key string, n int) error {
	if n < 1 {
		return nil
	}
	_, err := tx.ExecContext(ctx, `
		UPDATE queue_item
		SET deleted = 1
		WHERE id IN (
			SELECT id FROM queue_item
			WHERE name = ? AND key = ? AND deleted = 0
			ORDER BY id
			LIMIT ?
		)`,
		q.name, key, n)
	return err
}

// Remove sets deleted on the oldest value equal to value that is not yet deleted.
// The bool is false when no such row exists.
func (q *Queue) Remove(ctx context.Context, tx Tx, key string, value []byte) (bool, error) {
	if value == nil {
		value = []byte{}
	}
	result, err := tx.ExecContext(ctx, `
		UPDATE queue_item
		SET deleted = 1
		WHERE id = (
			SELECT id FROM queue_item
			WHERE name = ? AND key = ? AND deleted = 0 AND value = ?
			ORDER BY id
			LIMIT 1
		)`,
		q.name, key, value)
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}

// Clear sets deleted on every value for key that is not yet deleted.
func (q *Queue) Clear(ctx context.Context, tx Tx, key string) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE queue_item
		SET deleted = 1
		WHERE name = ? AND key = ? AND deleted = 0`,
		q.name, key)
	return err
}

// Purge removes rows already marked deleted for this queue and returns how many were removed.
func (q *Queue) Purge(ctx context.Context, tx Tx) (int, error) {
	result, err := tx.ExecContext(ctx, `
		DELETE FROM queue_item
		WHERE name = ? AND deleted = 1`,
		q.name)
	if err != nil {
		return 0, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	return int(n), nil
}
