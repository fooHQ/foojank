package handler_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/foohq/foojank/internal/directory"
	"github.com/foohq/foojank/internal/gateway/handler"
	"github.com/foohq/foojank/internal/log"
	protogw "github.com/foohq/foojank/proto/gateway"
)

func TestValidateRegisterAdapterRequest(t *testing.T) {
	tests := []struct {
		name    string
		req     protogw.RegisterAdapterRequest
		wantErr string
		wantIs  error
	}{
		{
			name: "valid",
			req:  protogw.RegisterAdapterRequest{AdapterID: "adapter-1"},
		},
		{
			name: "valid with config",
			req: protogw.RegisterAdapterRequest{
				AdapterID: "adapter-1",
				Config:    map[string]any{"url": "http://example"},
			},
		},
		{
			name:    "empty adapter id",
			req:     protogw.RegisterAdapterRequest{},
			wantErr: "adapter id is required",
		},
		{
			name:   "invalid adapter id",
			req:    protogw.RegisterAdapterRequest{AdapterID: "bad id"},
			wantIs: directory.ErrNameInvalid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := handler.ValidateRegisterAdapterRequest(tt.req)
			if tt.wantErr == "" && tt.wantIs == nil {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)
			}
			if tt.wantIs != nil {
				require.ErrorIs(t, err, tt.wantIs)
			}
		})
	}
}

func TestValidateUnregisterAdapterRequest(t *testing.T) {
	err := handler.ValidateUnregisterAdapterRequest(protogw.UnregisterAdapterRequest{AdapterID: "adapter-1"})
	require.NoError(t, err)

	err = handler.ValidateUnregisterAdapterRequest(protogw.UnregisterAdapterRequest{})
	require.EqualError(t, err, "adapter id is required")

	err = handler.ValidateUnregisterAdapterRequest(protogw.UnregisterAdapterRequest{AdapterID: "bad id"})
	require.ErrorIs(t, err, directory.ErrNameInvalid)
}

func TestValidateRegisterAgentRequest(t *testing.T) {
	valid := protogw.RegisterAgentRequest{
		AgentID: "agent",
		OS:      "linux",
		Arch:    "amd64",
	}

	tests := []struct {
		name    string
		req     protogw.RegisterAgentRequest
		wantErr string
		wantIs  error
	}{
		{
			name: "valid",
			req:  valid,
		},
		{
			name: "empty agent id",
			req: func() protogw.RegisterAgentRequest {
				req := valid
				req.AgentID = ""
				return req
			}(),
			wantErr: "agent id is required",
		},
		{
			name: "invalid agent id",
			req: func() protogw.RegisterAgentRequest {
				req := valid
				req.AgentID = "bad id"
				return req
			}(),
			wantIs: directory.ErrNameInvalid,
		},
		{
			name: "empty os",
			req: func() protogw.RegisterAgentRequest {
				req := valid
				req.OS = ""
				return req
			}(),
			wantErr: "os is required",
		},
		{
			name: "empty arch",
			req: func() protogw.RegisterAgentRequest {
				req := valid
				req.Arch = ""
				return req
			}(),
			wantErr: "arch is required",
		},
		{
			name: "valid with env",
			req: func() protogw.RegisterAgentRequest {
				req := valid
				req.Env = map[string]string{"TOKEN": "secret"}
				return req
			}(),
		},
		{
			name: "valid with empty env",
			req: func() protogw.RegisterAgentRequest {
				req := valid
				req.Env = map[string]string{}
				return req
			}(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := handler.ValidateRegisterAgentRequest(tt.req)
			if tt.wantErr == "" && tt.wantIs == nil {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)
			}
			if tt.wantIs != nil {
				require.ErrorIs(t, err, tt.wantIs)
			}
		})
	}
}

func TestValidateUnregisterAgentRequest(t *testing.T) {
	err := handler.ValidateUnregisterAgentRequest(protogw.UnregisterAgentRequest{AgentID: "agent"})
	require.NoError(t, err)

	err = handler.ValidateUnregisterAgentRequest(protogw.UnregisterAgentRequest{})
	require.EqualError(t, err, "agent id is required")

	err = handler.ValidateUnregisterAgentRequest(protogw.UnregisterAgentRequest{AgentID: "bad id"})
	require.ErrorIs(t, err, directory.ErrNameInvalid)
}

func TestValidateCreateJobRequest(t *testing.T) {
	valid := protogw.CreateJobRequest{
		AgentID: "agent",
		Command: "echo",
	}

	tests := []struct {
		name    string
		req     protogw.CreateJobRequest
		wantErr string
		wantIs  error
	}{
		{
			name: "valid",
			req:  valid,
		},
		{
			name: "valid with args and env",
			req: protogw.CreateJobRequest{
				AgentID: "agent",
				Command: "echo",
				Args:    []string{"hello"},
				Env:     []string{"A=b"},
			},
		},
		{
			name: "empty agent id",
			req: protogw.CreateJobRequest{
				Command: "echo",
			},
			wantErr: "agent id is required",
		},
		{
			name: "invalid agent id",
			req: protogw.CreateJobRequest{
				AgentID: "bad id",
				Command: "echo",
			},
			wantIs: directory.ErrNameInvalid,
		},
		{
			name: "empty command",
			req: protogw.CreateJobRequest{
				AgentID: "agent",
			},
			wantErr: "command is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := handler.ValidateCreateJobRequest(tt.req)
			if tt.wantErr == "" && tt.wantIs == nil {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)
			}
			if tt.wantIs != nil {
				require.ErrorIs(t, err, tt.wantIs)
			}
		})
	}
}

func TestValidateCancelJobRequest(t *testing.T) {
	err := handler.ValidateCancelJobRequest(protogw.CancelJobRequest{AgentID: "agent", JobID: "job1"})
	require.NoError(t, err)

	err = handler.ValidateCancelJobRequest(protogw.CancelJobRequest{JobID: "job1"})
	require.EqualError(t, err, "agent id is required")

	err = handler.ValidateCancelJobRequest(protogw.CancelJobRequest{AgentID: "bad id", JobID: "job1"})
	require.ErrorIs(t, err, directory.ErrNameInvalid)

	err = handler.ValidateCancelJobRequest(protogw.CancelJobRequest{AgentID: "agent"})
	require.EqualError(t, err, "job id is required")

	err = handler.ValidateCancelJobRequest(protogw.CancelJobRequest{AgentID: "agent", JobID: "bad id"})
	require.ErrorIs(t, err, directory.ErrNameInvalid)
}

func TestValidateJobInputRequest(t *testing.T) {
	err := handler.ValidateJobInputRequest(protogw.JobInputRequest{
		AgentID: "agent",
		JobID:   "job1",
		Data:    []byte("hello"),
	})
	require.NoError(t, err)

	err = handler.ValidateJobInputRequest(protogw.JobInputRequest{AgentID: "agent", JobID: "job1"})
	require.NoError(t, err)

	err = handler.ValidateJobInputRequest(protogw.JobInputRequest{JobID: "job1"})
	require.EqualError(t, err, "agent id is required")

	err = handler.ValidateJobInputRequest(protogw.JobInputRequest{AgentID: "bad id", JobID: "job1"})
	require.ErrorIs(t, err, directory.ErrNameInvalid)

	err = handler.ValidateJobInputRequest(protogw.JobInputRequest{AgentID: "agent"})
	require.EqualError(t, err, "job id is required")

	err = handler.ValidateJobInputRequest(protogw.JobInputRequest{AgentID: "agent", JobID: "bad id"})
	require.ErrorIs(t, err, directory.ErrNameInvalid)
}

func TestValidateJobOutputRequest(t *testing.T) {
	err := handler.ValidateJobOutputRequest(protogw.JobOutputRequest{AgentID: "agent", JobID: "job1", Offset: 12})
	require.NoError(t, err)

	err = handler.ValidateJobOutputRequest(protogw.JobOutputRequest{JobID: "job1"})
	require.EqualError(t, err, "agent id is required")

	err = handler.ValidateJobOutputRequest(protogw.JobOutputRequest{AgentID: "bad id", JobID: "job1"})
	require.ErrorIs(t, err, directory.ErrNameInvalid)

	err = handler.ValidateJobOutputRequest(protogw.JobOutputRequest{AgentID: "agent"})
	require.EqualError(t, err, "job id is required")

	err = handler.ValidateJobOutputRequest(protogw.JobOutputRequest{AgentID: "agent", JobID: "bad id"})
	require.ErrorIs(t, err, directory.ErrNameInvalid)
}

func TestHandlerRejectsInvalidRequest(t *testing.T) {
	h := handler.New(log.NewLogger("error", true), handler.Config{})
	ctx := context.Background()

	adapter := h.RegisterAdapter(ctx, nil, protogw.RegisterAdapterRequest{})
	require.EqualError(t, adapter.Error, "adapter id is required")

	unadapter := h.UnregisterAdapter(ctx, nil, protogw.UnregisterAdapterRequest{})
	require.EqualError(t, unadapter.Error, "adapter id is required")

	agent := h.RegisterAgent(ctx, nil, protogw.RegisterAgentRequest{})
	require.EqualError(t, agent.Error, "agent id is required")

	unagent := h.UnregisterAgent(ctx, nil, protogw.UnregisterAgentRequest{AgentID: "bad id"})
	require.ErrorIs(t, unagent.Error, directory.ErrNameInvalid)

	job := h.CreateJob(ctx, nil, protogw.CreateJobRequest{AgentID: "agent"})
	require.EqualError(t, job.Error, "command is required")

	cancel := h.CancelJob(ctx, nil, protogw.CancelJobRequest{AgentID: "agent"})
	require.EqualError(t, cancel.Error, "job id is required")

	input := h.WriteJobInput(ctx, nil, protogw.JobInputRequest{JobID: "job1"})
	require.EqualError(t, input.Error, "agent id is required")

	output := h.ReadJobOutput(ctx, nil, protogw.JobOutputRequest{AgentID: "bad id", JobID: "job1"})
	require.ErrorIs(t, output.Error, directory.ErrNameInvalid)
}
