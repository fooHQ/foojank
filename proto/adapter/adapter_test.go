package adapter_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/foohq/foojank/proto/adapter"
)

func TestMarshalUnmarshal(t *testing.T) {
	tests := []struct {
		name    string
		input   any
		want    any
		wantErr error
	}{
		{
			name: "RegisterAgent",
			input: adapter.RegisterAgent{
				AgentID: "agent1",
				OS:      "linux",
				Arch:    "amd64",
				Env:     map[string]string{"key1": "val1", "key2": "val2"},
			},
			want: adapter.RegisterAgent{
				AgentID: "agent1",
				OS:      "linux",
				Arch:    "amd64",
				Env:     map[string]string{"key1": "val1", "key2": "val2"},
			},
		},
		{
			name: "RegisterAgent with empty fields",
			input: adapter.RegisterAgent{
				AgentID: "",
				Env:     map[string]string{},
			},
			want: adapter.RegisterAgent{
				AgentID: "",
				Env:     nil,
			},
		},
		{
			name: "UnregisterAgent",
			input: adapter.UnregisterAgent{
				AgentID: "agent1",
			},
			want: adapter.UnregisterAgent{
				AgentID: "agent1",
			},
		},
		{
			name: "CreateJob",
			input: adapter.CreateJob{
				AgentID: "agent1",
				JobID:   "job1",
				Command: "echo",
				Args:    []string{"hello"},
				Env:     []string{"A=1", "B=2"},
			},
			want: adapter.CreateJob{
				AgentID: "agent1",
				JobID:   "job1",
				Command: "echo",
				Args:    []string{"hello"},
				Env:     []string{"A=1", "B=2"},
			},
		},
		{
			name: "CreateJob with empty slices",
			input: adapter.CreateJob{
				AgentID: "agent1",
				Args:    []string{},
				Env:     []string{},
			},
			want: adapter.CreateJob{
				AgentID: "agent1",
			},
		},
		{
			name: "CancelJob",
			input: adapter.CancelJob{
				AgentID: "agent1",
				JobID:   "job1",
			},
			want: adapter.CancelJob{
				AgentID: "agent1",
				JobID:   "job1",
			},
		},
		{
			name: "JobInput",
			input: adapter.JobInput{
				AgentID: "agent1",
				JobID:   "job1",
				Data:    []byte("hello"),
			},
			want: adapter.JobInput{
				AgentID: "agent1",
				JobID:   "job1",
				Data:    []byte("hello"),
			},
		},
		{
			name: "JobInput with empty data",
			input: adapter.JobInput{
				AgentID: "agent1",
				JobID:   "job1",
			},
			want: adapter.JobInput{
				AgentID: "agent1",
				JobID:   "job1",
				Data:    []byte{},
			},
		},
		{
			name: "pointer input",
			input: &adapter.RegisterAgent{
				AgentID: "agent1",
			},
			want: adapter.RegisterAgent{
				AgentID: "agent1",
			},
		},
		{
			name:    "unsupported type",
			input:   struct{}{},
			wantErr: adapter.ErrUnknownType,
		},
		{
			name:    "nil input",
			input:   nil,
			wantErr: adapter.ErrUnknownType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			marshaled, err := adapter.Marshal(tt.input)
			if tt.wantErr != nil {
				require.Error(t, err)
				require.Equal(t, tt.wantErr, err)
				return
			}
			require.NoError(t, err)
			require.NotEmpty(t, marshaled)

			unmarshaled, err := adapter.Unmarshal(marshaled)
			require.NoError(t, err)
			require.Equal(t, tt.want, unmarshaled)
		})
	}
}

func TestUnmarshalInvalidData(t *testing.T) {
	tests := []struct {
		name  string
		input []byte
	}{
		{name: "empty input", input: []byte{}},
		{name: "invalid data", input: []byte("invalid data")},
		{name: "nil input", input: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := adapter.Unmarshal(tt.input)
			require.Error(t, err)
		})
	}
}

func TestUnmarshalUnknownTag(t *testing.T) {
	// CBOR array of length 2 (0x82) with type tag 0 (0x00) and an empty
	// payload placeholder (0x00); tag 0 is not a known message type.
	_, err := adapter.Unmarshal([]byte{0x82, 0x00, 0x00})
	require.ErrorIs(t, err, adapter.ErrUnknownTag)
}

func TestUnmarshalInvalidArrayLength(t *testing.T) {
	// CBOR array of length 1 (0x81), which is not a valid message envelope.
	_, err := adapter.Unmarshal([]byte{0x81, 0x00})
	require.Error(t, err)
}

func TestUnmarshalTrailingBytes(t *testing.T) {
	marshaled, err := adapter.Marshal(adapter.RegisterAgent{AgentID: "agent1"})
	require.NoError(t, err)

	_, err = adapter.Unmarshal(append(marshaled, 0xFF))
	require.Error(t, err)
}
