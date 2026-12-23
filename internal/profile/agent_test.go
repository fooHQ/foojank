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

func TestParseAgent(t *testing.T) {
	raw := []byte(`{
		"kind": "agent",
		"name": "vessel",
		"servers": ["alpha", "beta"],
		"commands": [
			{
				"name": "ls",
				"description": "List a directory",
				"arguments": [
					{
						"name": "path",
						"description": "Directory to list",
						"type": "string",
						"required": true
					}
				]
			},
			{
				"name": "id",
				"description": "Identity",
				"arguments": []
			}
		],
		"options": {
			"timeout": "30s"
		}
	}`)

	agent, err := profile.ParseAgent(raw)
	require.NoError(t, err)
	require.Equal(t, profile.AgentKind, agent.Kind())
	require.Equal(t, "vessel", agent.Name())
	require.Equal(t, []string{"alpha", "beta"}, agent.Servers())

	cmds := agent.Commands()
	require.Len(t, cmds, 2)
	require.Equal(t, "ls", cmds[0].Name())
	require.Equal(t, "List a directory", cmds[0].Description())
	args := cmds[0].Arguments()
	require.Len(t, args, 1)
	require.Equal(t, "path", args[0].Name())
	require.Equal(t, "Directory to list", args[0].Description())
	require.Equal(t, "string", args[0].Type())
	require.True(t, args[0].Required())
	require.Equal(t, "id", cmds[1].Name())
	require.Empty(t, cmds[1].Arguments())
	require.Equal(t, map[string]any{"timeout": "30s"}, agent.Options())

	data, err := json.Marshal(agent)
	require.NoError(t, err)
	again, err := profile.ParseAgent(data)
	require.NoError(t, err)
	require.Equal(t, agent.Name(), again.Name())
	require.Equal(t, agent.Servers(), again.Servers())
	require.Equal(t, cmds[0].Description(), again.Commands()[0].Description())
	require.Equal(t, args[0].Type(), again.Commands()[0].Arguments()[0].Type())
	require.Equal(t, args[0].Description(), again.Commands()[0].Arguments()[0].Description())
	require.Equal(t, agent.Options(), again.Options())

	omitted, err := profile.ParseAgent([]byte(`{"kind":"agent","commands":[{"name":"ls","arguments":[{"name":"path","type":"string"}]}]}`))
	require.NoError(t, err)
	require.Empty(t, omitted.Commands()[0].Arguments()[0].Description())
}

func TestParseAgent_Schema(t *testing.T) {
	raw := []byte(`{
		"kind": "agent",
		"name": "",
		"servers": [],
		"commands": [
			{
				"name": "",
				"description": "",
				"arguments": [
					{
						"name": "",
						"description": "",
						"type": "",
						"required": false
					}
				]
			}
		],
		"options": {}
	}`)

	agent, err := profile.ParseAgent(raw)
	require.NoError(t, err)
	require.Equal(t, profile.AgentKind, agent.Kind())
	require.Empty(t, agent.Name())
	require.Empty(t, agent.Servers())
	require.Empty(t, agent.Options())

	cmds := agent.Commands()
	require.Len(t, cmds, 1)
	require.Empty(t, cmds[0].Name())
	require.Empty(t, cmds[0].Description())
	args := cmds[0].Arguments()
	require.Len(t, args, 1)
	require.Empty(t, args[0].Name())
	require.Empty(t, args[0].Description())
	require.Empty(t, args[0].Type())
	require.False(t, args[0].Required())
}

func TestParseAgent_MissingCollections(t *testing.T) {
	agent, err := profile.ParseAgent([]byte(`{"kind":"agent"}`))
	require.NoError(t, err)
	require.Empty(t, agent.Name())
	require.NotNil(t, agent.Servers())
	require.Empty(t, agent.Servers())
	require.NotNil(t, agent.Commands())
	require.Empty(t, agent.Commands())
	require.NotNil(t, agent.Options())
	require.Empty(t, agent.Options())
}

func TestParseAgent_Errors(t *testing.T) {
	_, err := profile.ParseAgent([]byte(`{"kind":"adapter"}`))
	require.ErrorIs(t, err, profile.ErrParserError)

	_, err = profile.ParseAgent([]byte(`{`))
	require.ErrorIs(t, err, profile.ErrParserError)

	_, err = profile.ParseAgent([]byte(`{"kind":"agent","servers":[{"name":"h"}]}`))
	require.ErrorIs(t, err, profile.ErrParserError)
}

func TestParseAgentFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "agent.json")
	err := os.WriteFile(path, []byte(`{"kind":"agent","name":"vessel"}`), 0o644)
	require.NoError(t, err)

	agent, err := profile.ParseAgentFile(path)
	require.NoError(t, err)
	require.Equal(t, "vessel", agent.Name())

	_, err = profile.ParseAgentFile(filepath.Join(dir, "missing.json"))
	require.Error(t, err)
	require.False(t, errors.Is(err, profile.ErrParserError))
}
