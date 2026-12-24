package profile_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/foohq/foojank/internal/profile"
)

func TestParseAdapter(t *testing.T) {
	raw := []byte(`{
		"kind": "adapter",
		"name": "queue",
		"bind": {
			"host": "127.0.0.1",
			"port": 8080
		},
		"options": {
			"token": "abc"
		}
	}`)

	adapter, err := profile.ParseAdapter(raw)
	require.NoError(t, err)
	require.Equal(t, profile.AdapterKind, adapter.Kind())
	require.Equal(t, "queue", adapter.Name())
	require.Equal(t, "127.0.0.1", adapter.Bind().Host())
	require.Equal(t, 8080, adapter.Bind().Port())
	require.Equal(t, map[string]any{"token": "abc"}, adapter.Options())

	data, err := json.Marshal(adapter)
	require.NoError(t, err)
	again, err := profile.ParseAdapter(data)
	require.NoError(t, err)
	require.Equal(t, adapter.Name(), again.Name())
	require.Equal(t, adapter.Bind().Host(), again.Bind().Host())
	require.Equal(t, adapter.Bind().Port(), again.Bind().Port())
	require.Equal(t, adapter.Options(), again.Options())
}

func TestParseAdapter_Schema(t *testing.T) {
	raw := []byte(`{
		"kind": "adapter",
		"name": "",
		"bind": {
			"host": "",
			"port": 0
		},
		"options": {}
	}`)

	adapter, err := profile.ParseAdapter(raw)
	require.NoError(t, err)
	require.Equal(t, profile.AdapterKind, adapter.Kind())
	require.Empty(t, adapter.Name())
	require.Empty(t, adapter.Bind().Host())
	require.Zero(t, adapter.Bind().Port())
	require.Empty(t, adapter.Options())
}

func TestParseAdapter_MissingCollections(t *testing.T) {
	adapter, err := profile.ParseAdapter([]byte(`{"kind":"adapter"}`))
	require.NoError(t, err)
	require.Empty(t, adapter.Name())
	require.Empty(t, adapter.Bind().Host())
	require.Zero(t, adapter.Bind().Port())
	require.NotNil(t, adapter.Options())
	require.Empty(t, adapter.Options())

	nulled, err := profile.ParseAdapter([]byte(`{"kind":"adapter","bind":null,"options":null}`))
	require.NoError(t, err)
	require.Empty(t, nulled.Bind().Host())
	require.Zero(t, nulled.Bind().Port())
	require.NotNil(t, nulled.Options())
	require.Empty(t, nulled.Options())
}

func TestParseAdapter_Errors(t *testing.T) {
	_, err := profile.ParseAdapter([]byte(`{"kind":"agent"}`))
	require.ErrorIs(t, err, profile.ErrParserError)

	_, err = profile.ParseAdapter([]byte(`{`))
	require.ErrorIs(t, err, profile.ErrParserError)

	_, err = profile.ParseAdapter([]byte(`{"kind":"adapter","bind":{"port":"8080"}}`))
	require.ErrorIs(t, err, profile.ErrParserError)

	_, err = profile.ParseAdapter([]byte(`{"kind":"adapter","options":[]}`))
	require.ErrorIs(t, err, profile.ErrParserError)
}

func TestParseAdapterFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "adapter.json")
	err := os.WriteFile(path, []byte(`{"kind":"adapter","name":"queue","bind":{"host":"0.0.0.0","port":9090}}`), 0o644)
	require.NoError(t, err)

	adapter, err := profile.ParseAdapterFile(path)
	require.NoError(t, err)
	require.Equal(t, "queue", adapter.Name())
	require.Equal(t, "0.0.0.0", adapter.Bind().Host())
	require.Equal(t, 9090, adapter.Bind().Port())

	_, err = profile.ParseAdapterFile(filepath.Join(dir, "missing.json"))
	require.Error(t, err)
	require.False(t, errors.Is(err, profile.ErrParserError))
}
