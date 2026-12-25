package launcher

import (
	"bytes"
	"context"
	"database/sql"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"

	"github.com/foohq/foojank/internal/sqlkv"
	"github.com/foohq/foojank/internal/sqlqueue"
	protogw "github.com/foohq/foojank/proto/gateway"
)

func TestGetRegistrations(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "launcher.db"))
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, db.Close())
	})

	registrations, err := sqlqueue.Open(ctx, db, "agent-registrations")
	require.NoError(t, err)
	require.NoError(t, registrations.Push(ctx, db, "adapter-1", []byte("A")))
	require.NoError(t, registrations.Push(ctx, db, "adapter-1", []byte("B")))

	adapterHost := host{
		db:            db,
		registrations: registrations,
		adapterID:     "adapter-1",
	}

	items, err := adapterHost.GetRegistrations(1)
	require.NoError(t, err)
	require.Equal(t, [][]byte{[]byte("A")}, items)

	require.NoError(t, adapterHost.AckRegistrations(1))

	items, err = adapterHost.GetRegistrations(1)
	require.NoError(t, err)
	require.Equal(t, [][]byte{[]byte("B")}, items)

	items, err = adapterHost.GetRegistrations(0)
	require.NoError(t, err)
	require.Empty(t, items)

	empty := host{
		db:            db,
		registrations: registrations,
		adapterID:     "missing",
	}
	items, err = empty.GetRegistrations(3)
	require.NoError(t, err)
	require.Empty(t, items)
}

func TestGetMessages(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "launcher.db"))
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, db.Close())
	})

	inbox, err := sqlqueue.Open(ctx, db, "agent-inbox")
	require.NoError(t, err)
	require.NoError(t, inbox.Push(ctx, db, "agent-1", []byte("A")))
	require.NoError(t, inbox.Push(ctx, db, "agent-1", []byte("B")))

	host := host{
		db:    db,
		queue: inbox,
	}

	items, err := host.GetMessages("agent-1", 1)
	require.NoError(t, err)
	require.Equal(t, [][]byte{[]byte("A")}, items)

	require.NoError(t, host.AckMessages("agent-1", 1))

	items, err = host.GetMessages("agent-1", 1)
	require.NoError(t, err)
	require.Equal(t, [][]byte{[]byte("B")}, items)

	items, err = host.GetMessages("missing", 3)
	require.NoError(t, err)
	require.Empty(t, items)
}

func TestReconcile(t *testing.T) {
	ctx := context.Background()
	db := openLauncherDB(t)
	adapters, err := sqlkv.Open(ctx, db, "adapters")
	require.NoError(t, err)

	var mu sync.Mutex
	var starts []string
	procs := map[string]*fakeProc{}

	l := New(nil, Config{
		DB:       db,
		Adapters: adapters,
		Start: func(_ context.Context, id string, payload []byte) (Process, error) {
			if bytes.Contains(payload, []byte("bad")) {
				return nil, ErrCommandNotConfigured
			}
			mu.Lock()
			starts = append(starts, id+":"+string(payload))
			proc := newFakeProc()
			procs[id] = proc
			mu.Unlock()
			return proc, nil
		},
	})

	l.reconcile(ctx)
	require.Empty(t, starts)

	require.NoError(t, adapters.Insert(ctx, db, "adapter-1", []byte("one")))
	l.reconcile(ctx)
	require.Equal(t, []string{"adapter-1:one"}, starts)

	l.reconcile(ctx)
	require.Equal(t, []string{"adapter-1:one"}, starts)

	mu.Lock()
	first := procs["adapter-1"]
	mu.Unlock()

	require.NoError(t, adapters.Delete(ctx, db, "adapter-1"))
	require.NoError(t, adapters.Insert(ctx, db, "adapter-1", []byte("two")))
	l.reconcile(ctx)
	mu.Lock()
	require.Equal(t, []string{"adapter-1:one", "adapter-1:two"}, starts)
	second := procs["adapter-1"]
	mu.Unlock()
	require.True(t, exited(first))
	require.False(t, exited(second))

	close(second.done)
	l.reconcile(ctx)
	mu.Lock()
	require.Len(t, starts, 3)
	mu.Unlock()

	require.NoError(t, adapters.Delete(ctx, db, "adapter-1"))
	require.NoError(t, adapters.Insert(ctx, db, "adapter-2", []byte("bad")))
	l.reconcile(ctx)
	l.reconcile(ctx)
	mu.Lock()
	require.Len(t, starts, 3)
	mu.Unlock()
}

func TestRunWakesAndStops(t *testing.T) {
	ctx := context.Background()
	db := openLauncherDB(t)
	adapters, err := sqlkv.Open(ctx, db, "adapters")
	require.NoError(t, err)

	bell := NewDoorbell()
	bell.Notify()
	bell.Notify()
	require.Len(t, bell.C(), 1)

	started := make(chan struct{})
	var proc *fakeProc
	l := New(nil, Config{
		DB:       db,
		Adapters: adapters,
		Wake:     bell.C(),
		Interval: time.Hour,
		Start: func(context.Context, string, []byte) (Process, error) {
			proc = newFakeProc()
			close(started)
			return proc, nil
		},
	})

	runCtx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		require.NoError(t, l.Run(runCtx))
		close(done)
	}()

	require.NoError(t, adapters.Insert(ctx, db, "adapter-1", []byte("one")))
	bell.Notify()

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("launcher did not start the adapter")
	}

	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("launcher did not return")
	}
	require.True(t, exited(proc))
}

func TestCommand(t *testing.T) {
	payload, err := protogw.Marshal(protogw.RegisterAdapterRequest{
		AdapterID: "adapter-1",
		Config:    map[string]any{CommandKey: "foojank-http-adapter"},
	})
	require.NoError(t, err)

	path, args, err := command("/opt/adapters", payload)
	require.NoError(t, err)
	require.Equal(t, "/opt/adapters/foojank-http-adapter", path)
	require.Empty(t, args)

	payload, err = protogw.Marshal(protogw.RegisterAdapterRequest{
		AdapterID: "adapter-1",
		Config:    map[string]any{CommandKey: "../foojank-http-adapter"},
	})
	require.NoError(t, err)
	_, _, err = command("/opt/adapters", payload)
	require.ErrorIs(t, err, ErrCommandNotConfigured)

	_, _, err = command("/opt/adapters", nil)
	require.ErrorIs(t, err, ErrCommandNotConfigured)
}

type fakeProc struct {
	done chan struct{}
	once sync.Once
}

func newFakeProc() *fakeProc {
	return &fakeProc{done: make(chan struct{})}
}

func (p *fakeProc) Done() <-chan struct{} {
	return p.done
}

func (p *fakeProc) Close() error {
	p.once.Do(func() {
		select {
		case <-p.done:
		default:
			close(p.done)
		}
	})
	return nil
}

func openLauncherDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "launcher.db"))
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, db.Close())
	})
	return db
}
