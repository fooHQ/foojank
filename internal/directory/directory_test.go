package directory

import (
	"context"
	"testing"
	"time"

	natsserver "github.com/nats-io/nats-server/v2/test"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/stretchr/testify/require"
)

func newJetStream(t *testing.T) jetstream.JetStream {
	t.Helper()

	opts := natsserver.DefaultTestOptions
	opts.Port = -1
	opts.JetStream = true
	opts.StoreDir = t.TempDir()
	s := natsserver.RunServer(&opts)
	t.Cleanup(s.Shutdown)

	nc, err := nats.Connect(s.ClientURL())
	require.NoError(t, err)
	t.Cleanup(nc.Close)

	js, err := jetstream.New(nc)
	require.NoError(t, err)
	return js
}

func TestOpenAgentDirectoryIdempotent(t *testing.T) {
	js := newJetStream(t)
	ctx := context.Background()

	dir, err := OpenAgentDirectory(ctx, js)
	require.NoError(t, err)
	require.NotNil(t, dir.store)

	dir, err = OpenAgentDirectory(ctx, js)
	require.NoError(t, err)
	require.NotNil(t, dir.store)
}

func TestOpenAgentDirectoryBucketExists(t *testing.T) {
	js := newJetStream(t)
	ctx := context.Background()

	_, err := js.CreateKeyValue(ctx, jetstream.KeyValueConfig{
		Bucket:      agentDirectoryName,
		Description: "different config",
	})
	require.NoError(t, err)

	_, err = OpenAgentDirectory(ctx, js)
	require.ErrorIs(t, err, ErrStorageExists)
}

func TestDirectoryCreateGetDelete(t *testing.T) {
	js := newJetStream(t)
	ctx := context.Background()

	dir, err := OpenAgentDirectory(ctx, js)
	require.NoError(t, err)

	entry, err := dir.Create(ctx, AgentDirectoryEntry{
		ID:        "agent1",
		Name:      "alpha",
		CreatedAt: time.Now(),
		Config: AgentBuildConfig{
			Extra: map[string]any{
				"key":     "val",
				"count":   float64(2),
				"enabled": true,
				"tags":    []any{"a"},
			},
		},
		Commands: map[string]AgentCommand{
			"ls": {
				Description: "List a directory",
				Arguments: []AgentArgument{
					{Name: "path", Type: "string", Required: true},
				},
			},
		},
		Servers: []string{"alpha", "beta"},
	})
	require.NoError(t, err)
	require.NotZero(t, entry.Revision)

	got, err := dir.Get(ctx, "agent1")
	require.NoError(t, err)
	require.Equal(t, "agent1", got.ID)
	require.Equal(t, "alpha", got.Name)
	require.Equal(t, map[string]any{
		"key":     "val",
		"count":   float64(2),
		"enabled": true,
		"tags":    []any{"a"},
	}, got.Config.Extra)
	require.Equal(t, []string{"alpha", "beta"}, got.Servers)
	require.Equal(t, "List a directory", got.Commands["ls"].Description)
	require.Equal(t, "path", got.Commands["ls"].Arguments[0].Name)
	require.Equal(t, "string", got.Commands["ls"].Arguments[0].Type)
	require.True(t, got.Commands["ls"].Arguments[0].Required)

	got, err = dir.Get(ctx, "alpha")
	require.NoError(t, err)
	require.Equal(t, "agent1", got.ID)

	_, err = dir.Create(ctx, AgentDirectoryEntry{
		ID:   "agent1",
		Name: "beta",
	})
	require.ErrorIs(t, err, ErrKeyExists)

	_, err = dir.Get(ctx, "missing")
	require.ErrorIs(t, err, ErrKeyNotFound)

	_, err = dir.Create(ctx, AgentDirectoryEntry{
		ID:   "bad key",
		Name: "name",
	})
	require.ErrorIs(t, err, ErrNameInvalid)
}

func TestAdapterDirectoryCreateGetDelete(t *testing.T) {
	js := newJetStream(t)
	ctx := context.Background()

	dir, err := OpenAdapterDirectory(ctx, js)
	require.NoError(t, err)

	createdAt := time.Now().UTC().Truncate(time.Second)
	entry, err := dir.Create(ctx, AdapterDirectoryEntry{
		ID:          "adapter1",
		Name:        "alpha",
		Description: "regional adapter",
		Gateway: EntryRef{
			ID:   "gw1",
			Name: "edge",
		},
		Host: "127.0.0.1",
		Port: 8080,
		Config: map[string]any{
			"endpoint": "https://example.test",
			"retries":  float64(3),
		},
		CreatedAt: createdAt,
	})
	require.NoError(t, err)
	require.NotZero(t, entry.Revision)

	got, err := dir.Get(ctx, "adapter1")
	require.NoError(t, err)
	require.Equal(t, "adapter1", got.ID)
	require.Equal(t, "alpha", got.Name)
	require.Equal(t, "regional adapter", got.Description)
	require.Equal(t, "gw1", got.Gateway.ID)
	require.Equal(t, "edge", got.Gateway.Name)
	require.Equal(t, "https://example.test", got.Config["endpoint"])
	require.Equal(t, float64(3), got.Config["retries"])
	require.Equal(t, "127.0.0.1", got.Host)
	require.Equal(t, 8080, got.Port)
	require.True(t, createdAt.Equal(got.CreatedAt))
	require.Equal(t, entry.Revision, got.Revision)

	got, err = dir.Get(ctx, "alpha")
	require.NoError(t, err)
	require.Equal(t, "adapter1", got.ID)

	listed, err := dir.List(ctx)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	require.Equal(t, "adapter1", listed[0].ID)

	got.Description = "updated"
	updated, err := dir.Update(ctx, got)
	require.NoError(t, err)
	require.NotEqual(t, got.Revision, updated.Revision)

	err = dir.Delete(ctx, updated)
	require.NoError(t, err)

	_, err = dir.Get(ctx, "adapter1")
	require.ErrorIs(t, err, ErrKeyNotFound)
}

func TestValidateKey(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		wantErr error
	}{
		{name: "alphanumeric", key: "foo123"},
		{name: "dotted", key: "foo.bar"},
		{name: "mixed charset", key: "Foo.123=bar_baz-abc"},
		{name: "slash", key: "foo/bar"},
		{name: "empty", key: "", wantErr: ErrNameInvalid},
		{name: "space", key: " ", wantErr: ErrNameInvalid},
		{name: "dot", key: ".", wantErr: ErrNameInvalid},
		{name: "leading dot", key: ".foo", wantErr: ErrNameInvalid},
		{name: "trailing dot", key: "foo.", wantErr: ErrNameInvalid},
		{name: "space inside", key: "foo bar", wantErr: ErrNameInvalid},
		{name: "bang", key: "foo!", wantErr: ErrNameInvalid},
		{name: "star token", key: "foo.*.bar", wantErr: ErrNameInvalid},
		{name: "gt token", key: "foo.>", wantErr: ErrNameInvalid},
		{name: "star", key: "*", wantErr: ErrNameInvalid},
		{name: "gt", key: ">", wantErr: ErrNameInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateKey(tt.key)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
		})
	}
}
