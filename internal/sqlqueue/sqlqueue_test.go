package sqlqueue_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"

	"github.com/foohq/foojank/internal/sqlqueue"
)

func TestQueue(t *testing.T) {
	ctx := context.Background()
	db := openDB(t)

	registrations, err := sqlqueue.Open(ctx, db, "agent-registrations")
	require.NoError(t, err)
	inbox, err := sqlqueue.Open(ctx, db, "agent-inbox")
	require.NoError(t, err)

	require.NoError(t, registrations.Push(ctx, db, "adapter-1", []byte("A")))
	require.NoError(t, registrations.Push(ctx, db, "adapter-1", []byte("B")))
	require.NoError(t, registrations.Push(ctx, db, "adapter-1", []byte("A")))
	require.NoError(t, registrations.Push(ctx, db, "adapter-2", []byte("A")))
	require.NoError(t, inbox.Push(ctx, db, "adapter-1", []byte("job")))

	items, err := registrations.Peek(ctx, db, "adapter-1", 2)
	require.NoError(t, err)
	require.Equal(t, [][]byte{[]byte("A"), []byte("B")}, items)

	items, err = registrations.Peek(ctx, db, "missing", 5)
	require.NoError(t, err)
	require.Empty(t, items)

	items, err = registrations.Peek(ctx, db, "adapter-1", 0)
	require.NoError(t, err)
	require.Empty(t, items)

	require.NoError(t, registrations.Discard(ctx, db, "adapter-1", 1))
	items, err = registrations.Peek(ctx, db, "adapter-1", 10)
	require.NoError(t, err)
	require.Equal(t, [][]byte{[]byte("B"), []byte("A")}, items)

	found, err := registrations.Remove(ctx, db, "adapter-1", []byte("A"))
	require.NoError(t, err)
	require.True(t, found)
	items, err = registrations.Peek(ctx, db, "adapter-1", 10)
	require.NoError(t, err)
	require.Equal(t, [][]byte{[]byte("B")}, items)

	found, err = registrations.Remove(ctx, db, "adapter-1", []byte("A"))
	require.NoError(t, err)
	require.False(t, found)

	items, err = registrations.Peek(ctx, db, "adapter-2", 10)
	require.NoError(t, err)
	require.Equal(t, [][]byte{[]byte("A")}, items)
	items, err = inbox.Peek(ctx, db, "adapter-1", 10)
	require.NoError(t, err)
	require.Equal(t, [][]byte{[]byte("job")}, items)

	require.NoError(t, registrations.Clear(ctx, db, "adapter-2"))
	items, err = registrations.Peek(ctx, db, "adapter-2", 10)
	require.NoError(t, err)
	require.Empty(t, items)
	items, err = registrations.Peek(ctx, db, "adapter-1", 10)
	require.NoError(t, err)
	require.Equal(t, [][]byte{[]byte("B")}, items)

	n, err := registrations.Purge(ctx, db)
	require.NoError(t, err)
	require.Equal(t, 3, n)
	items, err = registrations.Peek(ctx, db, "adapter-1", 10)
	require.NoError(t, err)
	require.Equal(t, [][]byte{[]byte("B")}, items)
	items, err = inbox.Peek(ctx, db, "adapter-1", 10)
	require.NoError(t, err)
	require.Equal(t, [][]byte{[]byte("job")}, items)

	n, err = inbox.Purge(ctx, db)
	require.NoError(t, err)
	require.Equal(t, 0, n)

	require.NoError(t, registrations.Discard(ctx, db, "adapter-1", 10))
	items, err = registrations.Peek(ctx, db, "adapter-1", 10)
	require.NoError(t, err)
	require.Empty(t, items)
}

func TestTransaction(t *testing.T) {
	ctx := context.Background()
	db := openDB(t)
	q, err := sqlqueue.Open(ctx, db, "agent-registrations")
	require.NoError(t, err)

	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	require.NoError(t, q.Push(ctx, tx, "adapter-1", nil))
	require.NoError(t, tx.Rollback())

	items, err := q.Peek(ctx, db, "adapter-1", 1)
	require.NoError(t, err)
	require.Empty(t, items)

	tx, err = db.BeginTx(ctx, nil)
	require.NoError(t, err)
	require.NoError(t, q.Push(ctx, tx, "adapter-1", nil))
	require.NoError(t, tx.Commit())

	items, err = q.Peek(ctx, db, "adapter-1", 1)
	require.NoError(t, err)
	require.Equal(t, [][]byte{[]byte{}}, items)
}

func TestOpenRejectsName(t *testing.T) {
	ctx := context.Background()
	db := openDB(t)
	_, err := sqlqueue.Open(ctx, db, "")
	require.Error(t, err)
	_, err = sqlqueue.Open(ctx, nil, "agent-inbox")
	require.Error(t, err)
}

func openDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "sqlqueue.db"))
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, db.Close())
	})
	return db
}
