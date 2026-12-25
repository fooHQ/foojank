package handler_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"

	"github.com/foohq/foojank/internal/gateway/handler"
	"github.com/foohq/foojank/internal/log"
	"github.com/foohq/foojank/internal/sqlkv"
	"github.com/foohq/foojank/internal/sqlqueue"
	protoadapter "github.com/foohq/foojank/proto/adapter"
	protogw "github.com/foohq/foojank/proto/gateway"
)

func TestAgentRegistrations(t *testing.T) {
	ctx := context.Background()
	db := openDB(t)

	registrations, err := sqlqueue.Open(ctx, db, "agent-registrations")
	require.NoError(t, err)
	agents, err := sqlkv.Open(ctx, db, "agents")
	require.NoError(t, err)
	adapters, err := sqlkv.Open(ctx, db, "adapters")
	require.NoError(t, err)

	h := handler.New(log.NewLogger("error", true), handler.Config{
		Registrations:    registrations,
		DB:               db,
		AllRegistrations: agents,
		Adapters:         adapters,
	})

	regA := mustMarshal(t, registeredAgent("A"))
	regB := mustMarshal(t, registeredAgent("B"))
	regC := mustMarshal(t, registeredAgent("C"))
	unregA := mustMarshal(t, protoadapter.UnregisterAgent{AgentID: "A"})

	mustRegisterAdapter(t, h, ctx, "adapter-1")
	mustRegisterAdapter(t, h, ctx, "adapter-2")
	mustRegisterAgent(t, h, ctx, "A")

	require.Equal(t, [][]byte{regA}, pending(t, db, registrations, "adapter-1"))
	require.Equal(t, [][]byte{regA}, pending(t, db, registrations, "adapter-2"))

	require.NoError(t, registrations.Discard(ctx, db, "adapter-1", 1))
	require.Empty(t, pending(t, db, registrations, "adapter-1"))
	require.Equal(t, [][]byte{regA}, pending(t, db, registrations, "adapter-2"))

	again := h.RegisterAgent(ctx, nil, agentRequest("A"))
	require.ErrorIs(t, again.Error, sqlkv.ErrNotInserted)
	require.Empty(t, pending(t, db, registrations, "adapter-1"))
	require.Equal(t, [][]byte{regA}, pending(t, db, registrations, "adapter-2"))

	mustRegisterAgent(t, h, ctx, "B")
	require.Equal(t, [][]byte{regB}, pending(t, db, registrations, "adapter-1"))
	require.Equal(t, [][]byte{
		regA,
		regB,
	}, pending(t, db, registrations, "adapter-2"))

	mustRegisterAdapter(t, h, ctx, "adapter-3")
	require.ElementsMatch(t, [][]byte{
		regA,
		regB,
	}, pending(t, db, registrations, "adapter-3"))

	adapterAgain := h.RegisterAdapter(ctx, nil, protogw.RegisterAdapterRequest{AdapterID: "adapter-3"})
	require.ErrorIs(t, adapterAgain.Error, sqlkv.ErrNotInserted)
	require.ElementsMatch(t, [][]byte{
		regA,
		regB,
	}, pending(t, db, registrations, "adapter-3"))

	require.NoError(t, registrations.Discard(ctx, db, "adapter-3", 2))
	mustRegisterAgent(t, h, ctx, "C")
	require.Equal(t, [][]byte{regC}, pending(t, db, registrations, "adapter-3"))

	resp := h.UnregisterAgent(ctx, nil, protogw.UnregisterAgentRequest{AgentID: "A"})
	require.NoError(t, resp.Error)
	require.Equal(t, [][]byte{
		regB,
		regC,
		unregA,
	}, pending(t, db, registrations, "adapter-1"))
	require.Equal(t, [][]byte{
		regB,
		regC,
	}, pending(t, db, registrations, "adapter-2"))
	require.Equal(t, [][]byte{
		regC,
		unregA,
	}, pending(t, db, registrations, "adapter-3"))

	mustRegisterAgent(t, h, ctx, "A")
	require.Equal(t, [][]byte{
		regB,
		regC,
		unregA,
		regA,
	}, pending(t, db, registrations, "adapter-1"))
	require.Equal(t, [][]byte{
		regB,
		regC,
		regA,
	}, pending(t, db, registrations, "adapter-2"))
	require.Equal(t, [][]byte{
		regC,
		unregA,
		regA,
	}, pending(t, db, registrations, "adapter-3"))
}

func mustRegisterAdapter(t *testing.T, h *handler.Handler, ctx context.Context, id string) {
	t.Helper()
	resp := h.RegisterAdapter(ctx, nil, protogw.RegisterAdapterRequest{AdapterID: id})
	require.NoError(t, resp.Error)
}

func mustRegisterAgent(t *testing.T, h *handler.Handler, ctx context.Context, id string) {
	t.Helper()
	resp := h.RegisterAgent(ctx, nil, agentRequest(id))
	require.NoError(t, resp.Error)
}

func agentRequest(id string) protogw.RegisterAgentRequest {
	return protogw.RegisterAgentRequest{
		AgentID: id,
		OS:      "linux",
		Arch:    "amd64",
	}
}

func registeredAgent(id string) protoadapter.RegisterAgent {
	req := agentRequest(id)
	return protoadapter.RegisterAgent{
		AgentID: req.AgentID,
		OS:      req.OS,
		Arch:    req.Arch,
		Env:     req.Env,
	}
}

func mustMarshal(t *testing.T, message any) []byte {
	t.Helper()
	data, err := protoadapter.Marshal(message)
	require.NoError(t, err)
	return data
}

type note struct {
	n int
}

func (n *note) Notify() {
	n.n++
}

func TestRegisterAdapterStoresConfig(t *testing.T) {
	ctx := context.Background()
	db := openDB(t)

	registrations, err := sqlqueue.Open(ctx, db, "agent-registrations")
	require.NoError(t, err)
	agents, err := sqlkv.Open(ctx, db, "agents")
	require.NoError(t, err)
	adapters, err := sqlkv.Open(ctx, db, "adapters")
	require.NoError(t, err)
	watch := &note{}
	h := handler.New(log.NewLogger("error", true), handler.Config{
		DB:               db,
		Registrations:    registrations,
		AllRegistrations: agents,
		Adapters:         adapters,
		Changes:          watch,
	})

	resp := h.RegisterAdapter(ctx, nil, protogw.RegisterAdapterRequest{
		AdapterID: "adapter-1",
		Config:    map[string]any{"command": "foojank-http-adapter"},
	})
	require.NoError(t, resp.Error)
	require.Equal(t, 1, watch.n)

	records, err := adapters.List(ctx, db)
	require.NoError(t, err)
	require.Len(t, records, 1)
	stored, err := protogw.Unmarshal(records[0].Payload)
	require.NoError(t, err)
	require.Equal(t, protogw.RegisterAdapterRequest{
		AdapterID: "adapter-1",
		Config:    map[string]any{"command": "foojank-http-adapter"},
	}, stored)

	again := h.RegisterAdapter(ctx, nil, protogw.RegisterAdapterRequest{
		AdapterID: "adapter-1",
		Config:    map[string]any{"command": "other"},
	})
	require.ErrorIs(t, again.Error, sqlkv.ErrNotInserted)
	require.Equal(t, 1, watch.n)

	removed := h.UnregisterAdapter(ctx, nil, protogw.UnregisterAdapterRequest{AdapterID: "adapter-1"})
	require.NoError(t, removed.Error)
	require.Equal(t, 2, watch.n)
	records, err = adapters.List(ctx, db)
	require.NoError(t, err)
	require.Empty(t, records)
}

func TestAgentMessages(t *testing.T) {
	ctx := context.Background()
	db := openDB(t)

	messages, err := sqlqueue.Open(ctx, db, "agent-messages")
	require.NoError(t, err)

	h := handler.New(log.NewLogger("error", true), handler.Config{
		DB:       db,
		Messages: messages,
	})

	created := h.CreateJob(ctx, nil, protogw.CreateJobRequest{
		AgentID: "agent-1",
		Command: "echo",
		Args:    []string{"hello"},
		Env:     []string{"A=1"},
	})
	require.NoError(t, created.Error)
	require.NotEmpty(t, created.JobID)

	cancelled := h.CancelJob(ctx, nil, protogw.CancelJobRequest{
		AgentID: "agent-1",
		JobID:   created.JobID,
	})
	require.NoError(t, cancelled.Error)

	input := h.WriteJobInput(ctx, nil, protogw.JobInputRequest{
		AgentID: "agent-1",
		JobID:   created.JobID,
		Data:    []byte("hello"),
	})
	require.NoError(t, input.Error)

	require.Equal(t, [][]byte{
		mustMarshal(t, protoadapter.CreateJob{
			AgentID: "agent-1",
			JobID:   created.JobID,
			Command: "echo",
			Args:    []string{"hello"},
			Env:     []string{"A=1"},
		}),
		mustMarshal(t, protoadapter.CancelJob{
			AgentID: "agent-1",
			JobID:   created.JobID,
		}),
		mustMarshal(t, protoadapter.JobInput{
			AgentID: "agent-1",
			JobID:   created.JobID,
			Data:    []byte("hello"),
		}),
	}, pending(t, db, messages, "agent-1"))
}

func pending(t *testing.T, db *sql.DB, q *sqlqueue.Queue, adapterID string) [][]byte {
	t.Helper()
	items, err := q.Peek(context.Background(), db, adapterID, 20)
	require.NoError(t, err)
	return items
}

func openDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "handler.db"))
	require.NoError(t, err)
	db.SetMaxOpenConns(1)
	t.Cleanup(func() {
		require.NoError(t, db.Close())
	})
	return db
}
