package sqlkv_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"

	"github.com/foohq/foojank/internal/sqlkv"
)

func TestStore(t *testing.T) {
	ctx := context.Background()
	db := openDB(t)

	agents, err := sqlkv.Open(ctx, db, "agent")
	require.NoError(t, err)
	adapters, err := sqlkv.Open(ctx, db, "adapter")
	require.NoError(t, err)

	err = agents.Insert(ctx, db, "a", []byte("payload-a"))
	require.NoError(t, err)
	err = agents.Insert(ctx, db, "a", []byte("other"))
	require.ErrorIs(t, err, sqlkv.ErrNotInserted)

	got, err := agents.Get(ctx, db, "a")
	require.NoError(t, err)
	require.Equal(t, []byte("payload-a"), got)

	_, err = agents.Get(ctx, db, "missing")
	require.ErrorIs(t, err, sqlkv.ErrNotFound)

	err = agents.Insert(ctx, db, "b", nil)
	require.NoError(t, err)
	got, err = agents.Get(ctx, db, "b")
	require.NoError(t, err)
	require.Equal(t, []byte{}, got)

	records, err := agents.List(ctx, db)
	require.NoError(t, err)
	require.Equal(t, []sqlkv.Record{
		{ID: "a", Payload: []byte("payload-a")},
		{ID: "b", Payload: []byte{}},
	}, records)

	require.NoError(t, agents.Delete(ctx, db, "missing"))
	require.NoError(t, agents.Delete(ctx, db, "a"))
	_, err = agents.Get(ctx, db, "a")
	require.ErrorIs(t, err, sqlkv.ErrNotFound)

	err = adapters.Insert(ctx, db, "adapter-1", nil)
	require.NoError(t, err)
	records, err = adapters.List(ctx, db)
	require.NoError(t, err)
	require.Equal(t, []sqlkv.Record{{ID: "adapter-1", Payload: []byte{}}}, records)
	records, err = agents.List(ctx, db)
	require.NoError(t, err)
	require.Equal(t, []sqlkv.Record{{ID: "b", Payload: []byte{}}}, records)
}

func TestTransaction(t *testing.T) {
	ctx := context.Background()
	db := openDB(t)
	agents, err := sqlkv.Open(ctx, db, "agent")
	require.NoError(t, err)

	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	err = agents.Insert(ctx, tx, "a", []byte("payload"))
	require.NoError(t, err)
	require.NoError(t, tx.Rollback())

	_, err = agents.Get(ctx, db, "a")
	require.ErrorIs(t, err, sqlkv.ErrNotFound)

	tx, err = db.BeginTx(ctx, nil)
	require.NoError(t, err)
	err = agents.Insert(ctx, tx, "a", []byte("payload"))
	require.NoError(t, err)
	require.NoError(t, tx.Commit())

	got, err := agents.Get(ctx, db, "a")
	require.NoError(t, err)
	require.Equal(t, []byte("payload"), got)
}

func openDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "sqlkv.db"))
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, db.Close())
	})
	return db
}
