package daemon_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/foohq/foojank/proto/daemon"
)

func TestMarshalUnmarshal(t *testing.T) {
	testError := errors.New("test error")
	testUser := daemon.User{
		Name:        "ops",
		ID:          "UDUMMYUSERPUBLICKEY",
		Description: "operations user",
		PublicKey:   "UDUMMYUSERPUBLICKEY",
		JWT:         "header.payload.sig",
		Privileges:  []string{"pub", "sub"},
		CreatedAt:   1700000000,
		ExpiresAt:   1800000000,
	}
	testAgent := daemon.Agent{
		ID:          "UDUMMYAGENTPUBLICKEY",
		Name:        "web",
		Description: "web agent",
		Gateway: daemon.Ref{
			ID:   "UDUMMYGATEWAYPUBLICKEY",
			Name: "gw1",
		},
		JWT: "header.payload.sig",
		Key: "SUDUMMYAGENTSEED",
		Extra: map[string]any{
			"key1": "val1",
			"key2": "val2",
		},
		Commands: map[string]daemon.AgentCommand{
			"ls": {
				Description: "List a directory",
				Arguments: []daemon.AgentArgument{
					{Name: "path", Type: "string", Required: true},
					{Name: "all", Type: "bool"},
				},
			},
		},
		Servers:   []string{"alpha", "beta"},
		CreatedAt: 1700000000,
	}
	testGateway := daemon.Gateway{
		ID:          "UDUMMYGATEWAYPUBLICKEY",
		Name:        "gw1",
		Description: "edge gateway",
		PublicKey:   "UDUMMYGATEWAYPUBLICKEY",
		JWT:         "header.payload.sig",
		Extra:       map[string]string{"key1": "val1", "key2": "val2"},
		CreatedAt:   1700000000,
	}
	testRole := daemon.Role{
		Name:        "operator",
		Description: "operator role",
		Privileges:  []string{"USER.CREATE", "USER.GET"},
		CreatedAt:   1700000000,
	}
	testAdapter := daemon.Adapter{
		ID:          "adapter1",
		Name:        "azqueue",
		Description: "azure queue adapter",
		Gateway: daemon.Ref{
			ID:   "UDUMMYGATEWAYPUBLICKEY",
			Name: "gw1",
		},
		Host: "127.0.0.1",
		Port: 8080,
		Extra: map[string]any{
			"blob":     []byte{0x01, 0x02},
			"count":    int64(2),
			"enabled":  true,
			"endpoint": "https://example.test",
			"extra":    map[string]any{"region": "us"},
			"note":     nil,
			"ratio":    1.5,
			"retries":  float64(3),
			"tags":     []any{"a", "b"},
		},
		CreatedAt: 1700000000,
	}
	testJob := daemon.Job{
		ID: "job1",
		Gateway: daemon.Ref{
			ID:   "UDUMMYGATEWAYPUBLICKEY",
			Name: "gw1",
		},
		Agent: daemon.Ref{
			ID:   "UDUMMYAGENTPUBLICKEY",
			Name: "web",
		},
		WorkerID: "worker1",
		Command:  "echo",
		Args:     []string{"hello"},
		Env:      []string{"A=1", "B=2"},
		Status: daemon.JobStatus{
			Status:    "running",
			Error:     "exited",
			UpdatedAt: 1700000001,
		},
		CreatedAt: 1700000000,
	}

	tests := []struct {
		name    string
		input   any
		want    any
		wantErr error
	}{
		{
			name: "CreateUserRequest",
			input: daemon.CreateUserRequest{
				Name:        "ops",
				Description: "operations user",
				PublicKey:   "UDUMMYUSERPUBLICKEY",
				Privileges:  []string{"pub", "sub"},
			},
			want: daemon.CreateUserRequest{
				Name:        "ops",
				Description: "operations user",
				PublicKey:   "UDUMMYUSERPUBLICKEY",
				Privileges:  []string{"pub", "sub"},
			},
		},
		{
			name: "CreateUserRequest with empty fields",
			input: daemon.CreateUserRequest{
				Privileges: []string{},
			},
			want: daemon.CreateUserRequest{
				Privileges: nil,
			},
		},
		{
			name: "CreateUserResponse",
			input: daemon.CreateUserResponse{
				ID: "UDUMMYUSERPUBLICKEY",
			},
			want: daemon.CreateUserResponse{
				ID: "UDUMMYUSERPUBLICKEY",
			},
		},
		{
			name:  "CreateUserResponse with error",
			input: daemon.CreateUserResponse{Error: testError},
			want:  daemon.CreateUserResponse{Error: testError},
		},
		{
			name: "GetUserRequest",
			input: daemon.GetUserRequest{
				UserRef: "ops",
			},
			want: daemon.GetUserRequest{
				UserRef: "ops",
			},
		},
		{
			name: "GetUserResponse",
			input: daemon.GetUserResponse{
				User: testUser,
			},
			want: daemon.GetUserResponse{
				User: testUser,
			},
		},
		{
			name:  "GetUserResponse with error",
			input: daemon.GetUserResponse{Error: testError},
			want:  daemon.GetUserResponse{Error: testError},
		},
		{
			name:  "ListUsersRequest",
			input: daemon.ListUsersRequest{},
			want:  daemon.ListUsersRequest{},
		},
		{
			name: "ListUsersResponse",
			input: daemon.ListUsersResponse{
				Users: []daemon.User{testUser},
			},
			want: daemon.ListUsersResponse{
				Users: []daemon.User{testUser},
			},
		},
		{
			name: "ListUsersResponse with empty slice",
			input: daemon.ListUsersResponse{
				Users: []daemon.User{},
			},
			want: daemon.ListUsersResponse{
				Users: nil,
			},
		},
		{
			name:  "ListUsersResponse with error",
			input: daemon.ListUsersResponse{Error: testError},
			want:  daemon.ListUsersResponse{Error: testError},
		},
		{
			name:  "IssueJWTRequest",
			input: daemon.IssueJWTRequest{},
			want:  daemon.IssueJWTRequest{},
		},
		{
			name: "IssueJWTResponse",
			input: daemon.IssueJWTResponse{
				JWT: "header.payload.sig",
			},
			want: daemon.IssueJWTResponse{
				JWT: "header.payload.sig",
			},
		},
		{
			name:  "IssueJWTResponse with error",
			input: daemon.IssueJWTResponse{Error: testError},
			want:  daemon.IssueJWTResponse{Error: testError},
		},
		{
			name: "CreateAgentRequest",
			input: daemon.CreateAgentRequest{
				Name:        "web",
				Description: "web agent",
				GatewayRef:  "gw1",
				Extra: map[string]any{
					"key1":    "val1",
					"key2":    "val2",
					"count":   int64(2),
					"enabled": true,
				},
				Commands: testAgent.Commands,
				Servers:  testAgent.Servers,
			},
			want: daemon.CreateAgentRequest{
				Name:        "web",
				Description: "web agent",
				GatewayRef:  "gw1",
				Extra: map[string]any{
					"key1":    "val1",
					"key2":    "val2",
					"count":   int64(2),
					"enabled": true,
				},
				Commands: testAgent.Commands,
				Servers:  testAgent.Servers,
			},
		},
		{
			name: "CreateAgentRequest with empty fields",
			input: daemon.CreateAgentRequest{
				Extra:    map[string]any{},
				Commands: map[string]daemon.AgentCommand{},
			},
			want: daemon.CreateAgentRequest{},
		},
		{
			name:  "CreateAgentResponse",
			input: daemon.CreateAgentResponse{},
			want:  daemon.CreateAgentResponse{},
		},
		{
			name:  "CreateAgentResponse with error",
			input: daemon.CreateAgentResponse{Error: testError},
			want:  daemon.CreateAgentResponse{Error: testError},
		},
		{
			name: "GetAgentRequest",
			input: daemon.GetAgentRequest{
				AgentRef: "web",
			},
			want: daemon.GetAgentRequest{
				AgentRef: "web",
			},
		},
		{
			name: "GetAgentResponse",
			input: daemon.GetAgentResponse{
				Agent: testAgent,
			},
			want: daemon.GetAgentResponse{
				Agent: testAgent,
			},
		},
		{
			name:  "GetAgentResponse with error",
			input: daemon.GetAgentResponse{Error: testError},
			want:  daemon.GetAgentResponse{Error: testError},
		},
		{
			name: "GetAgentResponse with extra values",
			input: daemon.GetAgentResponse{
				Agent: daemon.Agent{
					Extra: map[string]any{
						"blob":     []byte{0x01, 0x02},
						"count":    int64(2),
						"enabled":  true,
						"endpoint": "https://example.test",
						"extra":    map[string]any{"region": "us"},
						"note":     nil,
						"ratio":    1.5,
						"tags":     []any{"a", "b"},
					},
				},
			},
			want: daemon.GetAgentResponse{
				Agent: daemon.Agent{
					Extra: map[string]any{
						"blob":     []byte{0x01, 0x02},
						"count":    int64(2),
						"enabled":  true,
						"endpoint": "https://example.test",
						"extra":    map[string]any{"region": "us"},
						"note":     nil,
						"ratio":    1.5,
						"tags":     []any{"a", "b"},
					},
				},
			},
		},
		{
			name: "GetAgentResponse with empty extra",
			input: daemon.GetAgentResponse{
				Agent: daemon.Agent{
					Extra: map[string]any{},
				},
			},
			want: daemon.GetAgentResponse{},
		},
		{
			name:  "ListAgentsRequest",
			input: daemon.ListAgentsRequest{},
			want:  daemon.ListAgentsRequest{},
		},
		{
			name: "ListAgentsResponse",
			input: daemon.ListAgentsResponse{
				Agents: []daemon.Agent{testAgent},
			},
			want: daemon.ListAgentsResponse{
				Agents: []daemon.Agent{testAgent},
			},
		},
		{
			name: "ListAgentsResponse with empty slice",
			input: daemon.ListAgentsResponse{
				Agents: []daemon.Agent{},
			},
			want: daemon.ListAgentsResponse{
				Agents: nil,
			},
		},
		{
			name:  "ListAgentsResponse with error",
			input: daemon.ListAgentsResponse{Error: testError},
			want:  daemon.ListAgentsResponse{Error: testError},
		},
		{
			name: "CreateGatewayRequest",
			input: daemon.CreateGatewayRequest{
				Name:        "gw1",
				Description: "edge gateway",
				PublicKey:   "UDUMMYGATEWAYPUBLICKEY",
				Extra:       map[string]string{"key1": "val1", "key2": "val2"},
			},
			want: daemon.CreateGatewayRequest{
				Name:        "gw1",
				Description: "edge gateway",
				PublicKey:   "UDUMMYGATEWAYPUBLICKEY",
				Extra:       map[string]string{"key1": "val1", "key2": "val2"},
			},
		},
		{
			name: "CreateGatewayRequest with empty fields",
			input: daemon.CreateGatewayRequest{
				Extra: map[string]string{},
			},
			want: daemon.CreateGatewayRequest{},
		},
		{
			name: "CreateGatewayResponse",
			input: daemon.CreateGatewayResponse{
				ID: "UDUMMYGATEWAYPUBLICKEY",
			},
			want: daemon.CreateGatewayResponse{
				ID: "UDUMMYGATEWAYPUBLICKEY",
			},
		},
		{
			name:  "CreateGatewayResponse with error",
			input: daemon.CreateGatewayResponse{Error: testError},
			want:  daemon.CreateGatewayResponse{Error: testError},
		},
		{
			name: "GetGatewayRequest",
			input: daemon.GetGatewayRequest{
				GatewayRef: "gw1",
			},
			want: daemon.GetGatewayRequest{
				GatewayRef: "gw1",
			},
		},
		{
			name: "GetGatewayResponse",
			input: daemon.GetGatewayResponse{
				Gateway: testGateway,
			},
			want: daemon.GetGatewayResponse{
				Gateway: testGateway,
			},
		},
		{
			name:  "GetGatewayResponse with error",
			input: daemon.GetGatewayResponse{Error: testError},
			want:  daemon.GetGatewayResponse{Error: testError},
		},
		{
			name:  "ListGatewaysRequest",
			input: daemon.ListGatewaysRequest{},
			want:  daemon.ListGatewaysRequest{},
		},
		{
			name: "ListGatewaysResponse",
			input: daemon.ListGatewaysResponse{
				Gateways: []daemon.Gateway{testGateway},
			},
			want: daemon.ListGatewaysResponse{
				Gateways: []daemon.Gateway{testGateway},
			},
		},
		{
			name: "ListGatewaysResponse with empty slice",
			input: daemon.ListGatewaysResponse{
				Gateways: []daemon.Gateway{},
			},
			want: daemon.ListGatewaysResponse{
				Gateways: nil,
			},
		},
		{
			name:  "ListGatewaysResponse with error",
			input: daemon.ListGatewaysResponse{Error: testError},
			want:  daemon.ListGatewaysResponse{Error: testError},
		},
		{
			name: "CreateRoleRequest",
			input: daemon.CreateRoleRequest{
				Name:        "operator",
				Description: "operator role",
				Privileges:  []string{"USER.CREATE", "USER.GET"},
			},
			want: daemon.CreateRoleRequest{
				Name:        "operator",
				Description: "operator role",
				Privileges:  []string{"USER.CREATE", "USER.GET"},
			},
		},
		{
			name: "CreateRoleRequest with empty fields",
			input: daemon.CreateRoleRequest{
				Privileges: []string{},
			},
			want: daemon.CreateRoleRequest{
				Privileges: nil,
			},
		},
		{
			name:  "CreateRoleResponse",
			input: daemon.CreateRoleResponse{},
			want:  daemon.CreateRoleResponse{},
		},
		{
			name:  "CreateRoleResponse with error",
			input: daemon.CreateRoleResponse{Error: testError},
			want:  daemon.CreateRoleResponse{Error: testError},
		},
		{
			name: "GetRoleRequest",
			input: daemon.GetRoleRequest{
				RoleRef: "operator",
			},
			want: daemon.GetRoleRequest{
				RoleRef: "operator",
			},
		},
		{
			name: "GetRoleResponse",
			input: daemon.GetRoleResponse{
				Role: testRole,
			},
			want: daemon.GetRoleResponse{
				Role: testRole,
			},
		},
		{
			name:  "GetRoleResponse with error",
			input: daemon.GetRoleResponse{Error: testError},
			want:  daemon.GetRoleResponse{Error: testError},
		},
		{
			name:  "ListRolesRequest",
			input: daemon.ListRolesRequest{},
			want:  daemon.ListRolesRequest{},
		},
		{
			name: "ListRolesResponse",
			input: daemon.ListRolesResponse{
				Roles: []daemon.Role{testRole},
			},
			want: daemon.ListRolesResponse{
				Roles: []daemon.Role{testRole},
			},
		},
		{
			name: "ListRolesResponse with empty slice",
			input: daemon.ListRolesResponse{
				Roles: []daemon.Role{},
			},
			want: daemon.ListRolesResponse{
				Roles: nil,
			},
		},
		{
			name:  "ListRolesResponse with error",
			input: daemon.ListRolesResponse{Error: testError},
			want:  daemon.ListRolesResponse{Error: testError},
		},
		{
			name: "DeleteRoleRequest",
			input: daemon.DeleteRoleRequest{
				RoleRef: "operator",
			},
			want: daemon.DeleteRoleRequest{
				RoleRef: "operator",
			},
		},
		{
			name:  "DeleteRoleResponse",
			input: daemon.DeleteRoleResponse{},
			want:  daemon.DeleteRoleResponse{},
		},
		{
			name:  "DeleteRoleResponse with error",
			input: daemon.DeleteRoleResponse{Error: testError},
			want:  daemon.DeleteRoleResponse{Error: testError},
		},
		{
			name: "UpdateUserRequest",
			input: daemon.UpdateUserRequest{
				UserRef:         "ops",
				Description:     "updated",
				IsDescription:   true,
				SetPrivileges:   []string{"USER.GET"},
				UnsetPrivileges: []string{"USER.CREATE"},
			},
			want: daemon.UpdateUserRequest{
				UserRef:         "ops",
				Description:     "updated",
				IsDescription:   true,
				SetPrivileges:   []string{"USER.GET"},
				UnsetPrivileges: []string{"USER.CREATE"},
			},
		},
		{
			name: "UpdateUserRequest with empty slices",
			input: daemon.UpdateUserRequest{
				UserRef:         "ops",
				SetPrivileges:   []string{},
				UnsetPrivileges: []string{},
			},
			want: daemon.UpdateUserRequest{
				UserRef: "ops",
			},
		},
		{
			name:  "UpdateUserResponse",
			input: daemon.UpdateUserResponse{},
			want:  daemon.UpdateUserResponse{},
		},
		{
			name:  "UpdateUserResponse with error",
			input: daemon.UpdateUserResponse{Error: testError},
			want:  daemon.UpdateUserResponse{Error: testError},
		},
		{
			name: "JobStartedRequest",
			input: daemon.JobStartedRequest{
				JobRef: "job1",
			},
			want: daemon.JobStartedRequest{
				JobRef: "job1",
			},
		},
		{
			name: "JobStartedRequest with error",
			input: daemon.JobStartedRequest{
				JobRef: "job1",
				Error:  testError,
			},
			want: daemon.JobStartedRequest{
				JobRef: "job1",
				Error:  testError,
			},
		},
		{
			name: "JobCancelledRequest",
			input: daemon.JobCancelledRequest{
				JobRef: "job1",
			},
			want: daemon.JobCancelledRequest{
				JobRef: "job1",
			},
		},
		{
			name: "JobCancelledRequest with error",
			input: daemon.JobCancelledRequest{
				JobRef: "job1",
				Error:  testError,
			},
			want: daemon.JobCancelledRequest{
				JobRef: "job1",
				Error:  testError,
			},
		},
		{
			name: "JobStatusRequest",
			input: daemon.JobStatusRequest{
				JobRef: "job1",
				Status: 0,
			},
			want: daemon.JobStatusRequest{
				JobRef: "job1",
				Status: 0,
			},
		},
		{
			name: "JobStatusRequest with error",
			input: daemon.JobStatusRequest{
				JobRef: "job1",
				Status: 130,
				Error:  testError,
			},
			want: daemon.JobStatusRequest{
				JobRef: "job1",
				Status: 130,
				Error:  testError,
			},
		},
		{
			name:  "UpdateJobResponse",
			input: daemon.UpdateJobResponse{},
			want:  daemon.UpdateJobResponse{},
		},
		{
			name:  "UpdateJobResponse with error",
			input: daemon.UpdateJobResponse{Error: testError},
			want:  daemon.UpdateJobResponse{Error: testError},
		},
		{
			name: "CreateJobRequest",
			input: daemon.CreateJobRequest{
				AgentRef: "web",
				Command:  "echo",
				Args:     []string{"hello"},
				Env:      []string{"A=1", "B=2"},
			},
			want: daemon.CreateJobRequest{
				AgentRef: "web",
				Command:  "echo",
				Args:     []string{"hello"},
				Env:      []string{"A=1", "B=2"},
			},
		},
		{
			name: "CreateJobRequest with empty slices",
			input: daemon.CreateJobRequest{
				AgentRef: "web",
				Args:     []string{},
				Env:      []string{},
			},
			want: daemon.CreateJobRequest{
				AgentRef: "web",
			},
		},
		{
			name: "CreateJobResponse",
			input: daemon.CreateJobResponse{
				JobID: "job1",
			},
			want: daemon.CreateJobResponse{
				JobID: "job1",
			},
		},
		{
			name:  "CreateJobResponse with error",
			input: daemon.CreateJobResponse{Error: testError},
			want:  daemon.CreateJobResponse{Error: testError},
		},
		{
			name: "GetJobRequest",
			input: daemon.GetJobRequest{
				JobRef: "job1",
			},
			want: daemon.GetJobRequest{
				JobRef: "job1",
			},
		},
		{
			name: "GetJobResponse",
			input: daemon.GetJobResponse{
				Job: testJob,
			},
			want: daemon.GetJobResponse{
				Job: testJob,
			},
		},
		{
			name: "GetJobResponse with empty slices",
			input: daemon.GetJobResponse{
				Job: daemon.Job{
					ID:   "job1",
					Args: []string{},
					Env:  []string{},
				},
			},
			want: daemon.GetJobResponse{
				Job: daemon.Job{
					ID: "job1",
				},
			},
		},
		{
			name:  "GetJobResponse with error",
			input: daemon.GetJobResponse{Error: testError},
			want:  daemon.GetJobResponse{Error: testError},
		},
		{
			name: "ListJobsRequest",
			input: daemon.ListJobsRequest{
				AgentRef: "UDUMMYAGENTPUBLICKEY",
			},
			want: daemon.ListJobsRequest{
				AgentRef: "UDUMMYAGENTPUBLICKEY",
			},
		},
		{
			name:  "ListJobsRequest with empty agent",
			input: daemon.ListJobsRequest{},
			want:  daemon.ListJobsRequest{},
		},
		{
			name: "ListJobsResponse",
			input: daemon.ListJobsResponse{
				Jobs: []daemon.Job{testJob},
			},
			want: daemon.ListJobsResponse{
				Jobs: []daemon.Job{testJob},
			},
		},
		{
			name: "ListJobsResponse with empty slice",
			input: daemon.ListJobsResponse{
				Jobs: []daemon.Job{},
			},
			want: daemon.ListJobsResponse{
				Jobs: nil,
			},
		},
		{
			name:  "ListJobsResponse with error",
			input: daemon.ListJobsResponse{Error: testError},
			want:  daemon.ListJobsResponse{Error: testError},
		},
		{
			name: "DeleteAgentRequest",
			input: daemon.DeleteAgentRequest{
				AgentRef: "web",
			},
			want: daemon.DeleteAgentRequest{
				AgentRef: "web",
			},
		},
		{
			name:  "DeleteAgentResponse",
			input: daemon.DeleteAgentResponse{},
			want:  daemon.DeleteAgentResponse{},
		},
		{
			name:  "DeleteAgentResponse with error",
			input: daemon.DeleteAgentResponse{Error: testError},
			want:  daemon.DeleteAgentResponse{Error: testError},
		},
		{
			name: "DeleteUserRequest",
			input: daemon.DeleteUserRequest{
				UserRef: "ops",
			},
			want: daemon.DeleteUserRequest{
				UserRef: "ops",
			},
		},
		{
			name:  "DeleteUserResponse",
			input: daemon.DeleteUserResponse{},
			want:  daemon.DeleteUserResponse{},
		},
		{
			name:  "DeleteUserResponse with error",
			input: daemon.DeleteUserResponse{Error: testError},
			want:  daemon.DeleteUserResponse{Error: testError},
		},
		{
			name: "DeleteGatewayRequest",
			input: daemon.DeleteGatewayRequest{
				GatewayRef: "gw1",
			},
			want: daemon.DeleteGatewayRequest{
				GatewayRef: "gw1",
			},
		},
		{
			name:  "DeleteGatewayResponse",
			input: daemon.DeleteGatewayResponse{},
			want:  daemon.DeleteGatewayResponse{},
		},
		{
			name:  "DeleteGatewayResponse with error",
			input: daemon.DeleteGatewayResponse{Error: testError},
			want:  daemon.DeleteGatewayResponse{Error: testError},
		},
		{
			name: "DeleteJobRequest",
			input: daemon.DeleteJobRequest{
				JobRef: "job1",
			},
			want: daemon.DeleteJobRequest{
				JobRef: "job1",
			},
		},
		{
			name:  "DeleteJobResponse",
			input: daemon.DeleteJobResponse{},
			want:  daemon.DeleteJobResponse{},
		},
		{
			name:  "DeleteJobResponse with error",
			input: daemon.DeleteJobResponse{Error: testError},
			want:  daemon.DeleteJobResponse{Error: testError},
		},
		{
			name: "CancelJobRequest",
			input: daemon.CancelJobRequest{
				JobRef: "job1",
			},
			want: daemon.CancelJobRequest{
				JobRef: "job1",
			},
		},
		{
			name:  "CancelJobResponse",
			input: daemon.CancelJobResponse{},
			want:  daemon.CancelJobResponse{},
		},
		{
			name:  "CancelJobResponse with error",
			input: daemon.CancelJobResponse{Error: testError},
			want:  daemon.CancelJobResponse{Error: testError},
		},
		{
			name: "GetJobOutputRequest",
			input: daemon.GetJobOutputRequest{
				JobRef: "job1",
				Offset: 12,
			},
			want: daemon.GetJobOutputRequest{
				JobRef: "job1",
				Offset: 12,
			},
		},
		{
			name: "GetJobOutputResponse",
			input: daemon.GetJobOutputResponse{
				Data: []byte("hello"),
			},
			want: daemon.GetJobOutputResponse{
				Data: []byte("hello"),
			},
		},
		{
			name:  "GetJobOutputResponse with empty data",
			input: daemon.GetJobOutputResponse{},
			want:  daemon.GetJobOutputResponse{Data: []byte{}},
		},
		{
			name: "GetJobOutputResponse with error",
			input: daemon.GetJobOutputResponse{
				Error: testError,
			},
			want: daemon.GetJobOutputResponse{
				Data:  []byte{},
				Error: testError,
			},
		},
		{
			name: "GetCommandRequest",
			input: daemon.GetCommandRequest{
				AgentRef: "UDUMMYAGENTPUBLICKEY",
				Name:     "ls",
			},
			want: daemon.GetCommandRequest{
				AgentRef: "UDUMMYAGENTPUBLICKEY",
				Name:     "ls",
			},
		},
		{
			name: "GetCommandResponse",
			input: daemon.GetCommandResponse{
				Command: testAgent.Commands["ls"],
			},
			want: daemon.GetCommandResponse{
				Command: testAgent.Commands["ls"],
			},
		},
		{
			name:  "GetCommandResponse with error",
			input: daemon.GetCommandResponse{Error: testError},
			want:  daemon.GetCommandResponse{Error: testError},
		},
		{
			name: "ListCommandsRequest",
			input: daemon.ListCommandsRequest{
				AgentRef: "UDUMMYAGENTPUBLICKEY",
			},
			want: daemon.ListCommandsRequest{
				AgentRef: "UDUMMYAGENTPUBLICKEY",
			},
		},
		{
			name: "ListCommandsResponse",
			input: daemon.ListCommandsResponse{
				Commands: testAgent.Commands,
			},
			want: daemon.ListCommandsResponse{
				Commands: testAgent.Commands,
			},
		},
		{
			name: "ListCommandsResponse with empty map",
			input: daemon.ListCommandsResponse{
				Commands: map[string]daemon.AgentCommand{},
			},
			want: daemon.ListCommandsResponse{
				Commands: nil,
			},
		},
		{
			name:  "ListCommandsResponse with error",
			input: daemon.ListCommandsResponse{Error: testError},
			want:  daemon.ListCommandsResponse{Error: testError},
		},
		{
			name: "ListAuditRequest",
			input: daemon.ListAuditRequest{
				Offset: 20,
				Limit:  50,
			},
			want: daemon.ListAuditRequest{
				Offset: 20,
				Limit:  50,
			},
		},
		{
			name: "ListAuditResponse",
			input: daemon.ListAuditResponse{
				Events: []daemon.Event{{}},
			},
			want: daemon.ListAuditResponse{
				Events: []daemon.Event{{}},
			},
		},
		{
			name: "ListAuditResponse with empty slice",
			input: daemon.ListAuditResponse{
				Events: []daemon.Event{},
			},
			want: daemon.ListAuditResponse{
				Events: nil,
			},
		},
		{
			name:  "ListAuditResponse with error",
			input: daemon.ListAuditResponse{Error: testError},
			want:  daemon.ListAuditResponse{Error: testError},
		},
		{
			name:  "HealthCheckRequest",
			input: daemon.HealthCheckRequest{},
			want:  daemon.HealthCheckRequest{},
		},
		{
			name: "HealthCheckResponse",
			input: daemon.HealthCheckResponse{
				Status: "ok",
			},
			want: daemon.HealthCheckResponse{
				Status: "ok",
			},
		},
		{
			name:  "HealthCheckResponse with error",
			input: daemon.HealthCheckResponse{Error: testError},
			want:  daemon.HealthCheckResponse{Error: testError},
		},
		{
			name: "CreateAdapterRequest",
			input: daemon.CreateAdapterRequest{
				Name:        "azqueue",
				Description: "azure queue adapter",
				GatewayRef:  "gw1",
				Host:        "127.0.0.1",
				Port:        8080,
				Extra:       testAdapter.Extra,
			},
			want: daemon.CreateAdapterRequest{
				Name:        "azqueue",
				Description: "azure queue adapter",
				GatewayRef:  "gw1",
				Host:        "127.0.0.1",
				Port:        8080,
				Extra:       testAdapter.Extra,
			},
		},
		{
			name: "CreateAdapterRequest with empty fields",
			input: daemon.CreateAdapterRequest{
				Extra: map[string]any{},
			},
			want: daemon.CreateAdapterRequest{},
		},
		{
			name: "CreateAdapterResponse",
			input: daemon.CreateAdapterResponse{
				ID: "adapter1",
			},
			want: daemon.CreateAdapterResponse{
				ID: "adapter1",
			},
		},
		{
			name:  "CreateAdapterResponse with error",
			input: daemon.CreateAdapterResponse{Error: testError},
			want:  daemon.CreateAdapterResponse{Error: testError},
		},
		{
			name: "GetAdapterRequest",
			input: daemon.GetAdapterRequest{
				AdapterRef: "azqueue",
			},
			want: daemon.GetAdapterRequest{
				AdapterRef: "azqueue",
			},
		},
		{
			name: "GetAdapterResponse",
			input: daemon.GetAdapterResponse{
				Adapter: testAdapter,
			},
			want: daemon.GetAdapterResponse{
				Adapter: testAdapter,
			},
		},
		{
			name:  "GetAdapterResponse with error",
			input: daemon.GetAdapterResponse{Error: testError},
			want:  daemon.GetAdapterResponse{Error: testError},
		},
		{
			name:  "ListAdaptersRequest",
			input: daemon.ListAdaptersRequest{},
			want:  daemon.ListAdaptersRequest{},
		},
		{
			name: "ListAdaptersResponse",
			input: daemon.ListAdaptersResponse{
				Adapters: []daemon.Adapter{testAdapter},
			},
			want: daemon.ListAdaptersResponse{
				Adapters: []daemon.Adapter{testAdapter},
			},
		},
		{
			name: "ListAdaptersResponse with empty slice",
			input: daemon.ListAdaptersResponse{
				Adapters: []daemon.Adapter{},
			},
			want: daemon.ListAdaptersResponse{
				Adapters: nil,
			},
		},
		{
			name:  "ListAdaptersResponse with error",
			input: daemon.ListAdaptersResponse{Error: testError},
			want:  daemon.ListAdaptersResponse{Error: testError},
		},
		{
			name: "DeleteAdapterRequest",
			input: daemon.DeleteAdapterRequest{
				AdapterRef: "azqueue",
			},
			want: daemon.DeleteAdapterRequest{
				AdapterRef: "azqueue",
			},
		},
		{
			name:  "DeleteAdapterResponse",
			input: daemon.DeleteAdapterResponse{},
			want:  daemon.DeleteAdapterResponse{},
		},
		{
			name:  "DeleteAdapterResponse with error",
			input: daemon.DeleteAdapterResponse{Error: testError},
			want:  daemon.DeleteAdapterResponse{Error: testError},
		},
		{
			name: "pointer input",
			input: &daemon.CreateUserRequest{
				Name: "ops",
			},
			want: daemon.CreateUserRequest{
				Name: "ops",
			},
		},
		{
			name:    "Unsupported type",
			input:   struct{}{},
			wantErr: daemon.ErrUnknownType,
		},
		{
			name:    "Nil input",
			input:   nil,
			wantErr: daemon.ErrUnknownType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			marshaled, err := daemon.Marshal(tt.input)
			if tt.wantErr != nil {
				require.Error(t, err)
				require.Equal(t, tt.wantErr, err)
				return
			}
			require.NoError(t, err)
			require.NotEmpty(t, marshaled)

			unmarshaled, err := daemon.Unmarshal(marshaled)
			require.NoError(t, err)
			require.Equal(t, tt.want, unmarshaled)
		})
	}
}

func TestUnmarshalInvalidData(t *testing.T) {
	tests := []struct {
		name    string
		input   []byte
		wantErr bool
	}{
		{
			name:    "Empty input",
			input:   []byte{},
			wantErr: true,
		},
		{
			name:    "Invalid data",
			input:   []byte("invalid data"),
			wantErr: true,
		},
		{
			name:    "Nil input",
			input:   nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := daemon.Unmarshal(tt.input)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestUnmarshalUnknownTag(t *testing.T) {
	// CBOR array of length 2 (0x82) with type tag 0 (0x00) and an empty
	// payload placeholder (0x00); tag 0 is not a known message type.
	_, err := daemon.Unmarshal([]byte{0x82, 0x00, 0x00})
	require.ErrorIs(t, err, daemon.ErrUnknownTag)
}

func TestUnmarshalInvalidArrayLength(t *testing.T) {
	// CBOR array of length 1 (0x81), which is not a valid message envelope.
	_, err := daemon.Unmarshal([]byte{0x81, 0x00})
	require.Error(t, err)
}

func TestUnmarshalTrailingBytes(t *testing.T) {
	marshaled, err := daemon.Marshal(daemon.ListUsersRequest{})
	require.NoError(t, err)

	_, err = daemon.Unmarshal(append(marshaled, 0xFF))
	require.Error(t, err)
}

func TestCreateUserSubject(t *testing.T) {
	got := daemon.CreateUserSubject()
	require.Equal(t, "FJ.DAEMON.RPC.USER.CREATE", got)
}

func TestGetUserSubject(t *testing.T) {
	got := daemon.GetUserSubject()
	require.Equal(t, "FJ.DAEMON.RPC.USER.GET", got)
}

func TestListUsersSubject(t *testing.T) {
	got := daemon.ListUsersSubject()
	require.Equal(t, "FJ.DAEMON.RPC.USER.LIST", got)
}

func TestUpdateUserSubject(t *testing.T) {
	got := daemon.UpdateUserSubject()
	require.Equal(t, "FJ.DAEMON.RPC.USER.UPDATE", got)
}

func TestDeleteUserSubject(t *testing.T) {
	got := daemon.DeleteUserSubject()
	require.Equal(t, "FJ.DAEMON.RPC.USER.DELETE", got)
}

func TestIssueJWTSubject(t *testing.T) {
	got := daemon.IssueJWTSubject("UDUMMYUSERPUBLICKEY")
	require.Equal(t, "FJ.DAEMON.RPC.JWT.UDUMMYUSERPUBLICKEY.ISSUE", got)
}

func TestCreateAgentSubject(t *testing.T) {
	got := daemon.CreateAgentSubject()
	require.Equal(t, "FJ.DAEMON.RPC.AGENT.CREATE", got)
}

func TestGetAgentSubject(t *testing.T) {
	got := daemon.GetAgentSubject()
	require.Equal(t, "FJ.DAEMON.RPC.AGENT.GET", got)
}

func TestListAgentsSubject(t *testing.T) {
	got := daemon.ListAgentsSubject()
	require.Equal(t, "FJ.DAEMON.RPC.AGENT.LIST", got)
}

func TestDeleteAgentSubject(t *testing.T) {
	got := daemon.DeleteAgentSubject()
	require.Equal(t, "FJ.DAEMON.RPC.AGENT.DELETE", got)
}

func TestCreateGatewaySubject(t *testing.T) {
	got := daemon.CreateGatewaySubject()
	require.Equal(t, "FJ.DAEMON.RPC.GATEWAY.CREATE", got)
}

func TestGetGatewaySubject(t *testing.T) {
	got := daemon.GetGatewaySubject()
	require.Equal(t, "FJ.DAEMON.RPC.GATEWAY.GET", got)
}

func TestListGatewaysSubject(t *testing.T) {
	got := daemon.ListGatewaysSubject()
	require.Equal(t, "FJ.DAEMON.RPC.GATEWAY.LIST", got)
}

func TestDeleteGatewaySubject(t *testing.T) {
	got := daemon.DeleteGatewaySubject()
	require.Equal(t, "FJ.DAEMON.RPC.GATEWAY.DELETE", got)
}

func TestCreateRoleSubject(t *testing.T) {
	got := daemon.CreateRoleSubject()
	require.Equal(t, "FJ.DAEMON.RPC.ROLE.CREATE", got)
}

func TestGetRoleSubject(t *testing.T) {
	got := daemon.GetRoleSubject()
	require.Equal(t, "FJ.DAEMON.RPC.ROLE.GET", got)
}

func TestListRolesSubject(t *testing.T) {
	got := daemon.ListRolesSubject()
	require.Equal(t, "FJ.DAEMON.RPC.ROLE.LIST", got)
}

func TestDeleteRoleSubject(t *testing.T) {
	got := daemon.DeleteRoleSubject()
	require.Equal(t, "FJ.DAEMON.RPC.ROLE.DELETE", got)
}

func TestUpdateJobSubject(t *testing.T) {
	got := daemon.UpdateJobSubject()
	require.Equal(t, "FJ.DAEMON.RPC.JOB.UPDATE", got)
}

func TestCreateJobSubject(t *testing.T) {
	got := daemon.CreateJobSubject()
	require.Equal(t, "FJ.DAEMON.RPC.JOB.CREATE", got)
}

func TestGetJobSubject(t *testing.T) {
	got := daemon.GetJobSubject()
	require.Equal(t, "FJ.DAEMON.RPC.JOB.GET", got)
}

func TestListJobsSubject(t *testing.T) {
	got := daemon.ListJobsSubject()
	require.Equal(t, "FJ.DAEMON.RPC.JOB.LIST", got)
}

func TestDeleteJobSubject(t *testing.T) {
	got := daemon.DeleteJobSubject()
	require.Equal(t, "FJ.DAEMON.RPC.JOB.DELETE", got)
}

func TestCancelJobSubject(t *testing.T) {
	got := daemon.CancelJobSubject()
	require.Equal(t, "FJ.DAEMON.RPC.JOB.CANCEL", got)
}

func TestGetJobOutputSubject(t *testing.T) {
	got := daemon.GetJobOutputSubject()
	require.Equal(t, "FJ.DAEMON.RPC.JOB.OUTPUT", got)
}

func TestGetCommandSubject(t *testing.T) {
	got := daemon.GetCommandSubject()
	require.Equal(t, "FJ.DAEMON.RPC.COMMAND.GET", got)
}

func TestListCommandsSubject(t *testing.T) {
	got := daemon.ListCommandsSubject()
	require.Equal(t, "FJ.DAEMON.RPC.COMMAND.LIST", got)
}

func TestListAuditSubject(t *testing.T) {
	got := daemon.ListAuditSubject()
	require.Equal(t, "FJ.DAEMON.RPC.AUDIT.LIST", got)
}

func TestHealthCheckSubject(t *testing.T) {
	got := daemon.HealthCheckSubject()
	require.Equal(t, "FJ.DAEMON.RPC.HEALTH.CHECK", got)
}

func TestCreateAdapterSubject(t *testing.T) {
	got := daemon.CreateAdapterSubject()
	require.Equal(t, "FJ.DAEMON.RPC.ADAPTER.CREATE", got)
}

func TestGetAdapterSubject(t *testing.T) {
	got := daemon.GetAdapterSubject()
	require.Equal(t, "FJ.DAEMON.RPC.ADAPTER.GET", got)
}

func TestListAdaptersSubject(t *testing.T) {
	got := daemon.ListAdaptersSubject()
	require.Equal(t, "FJ.DAEMON.RPC.ADAPTER.LIST", got)
}

func TestDeleteAdapterSubject(t *testing.T) {
	got := daemon.DeleteAdapterSubject()
	require.Equal(t, "FJ.DAEMON.RPC.ADAPTER.DELETE", got)
}

func TestAdapterExtraUnsupportedValue(t *testing.T) {
	_, err := daemon.Marshal(daemon.CreateAdapterRequest{
		Extra: map[string]any{"bad": struct{}{}},
	})
	require.Error(t, err)
}

func TestAgentExtraUnsupportedValue(t *testing.T) {
	_, err := daemon.Marshal(daemon.GetAgentResponse{
		Agent: daemon.Agent{
			Extra: map[string]any{"bad": struct{}{}},
		},
	})
	require.Error(t, err)

	_, err = daemon.Marshal(daemon.CreateAgentRequest{
		Extra: map[string]any{"bad": struct{}{}},
	})
	require.Error(t, err)
}

func TestParseIssueJWTSubject(t *testing.T) {
	userID, ok := daemon.ParseIssueJWTSubject(daemon.IssueJWTSubject("UDUMMYUSERPUBLICKEY"))
	require.True(t, ok)
	require.Equal(t, "UDUMMYUSERPUBLICKEY", userID)
}

func TestParseIssueJWTSubjectInvalid(t *testing.T) {
	tests := []struct {
		name    string
		subject string
	}{
		{
			name:    "empty",
			subject: "",
		},
		{
			name:    "too short",
			subject: "FJ.DAEMON.RPC.JWT.ISSUE",
		},
		{
			name:    "wrong prefix",
			subject: "XX.DAEMON.RPC.JWT.UDUMMYUSERPUBLICKEY.ISSUE",
		},
		{
			name:    "user subject",
			subject: daemon.CreateUserSubject(),
		},
		{
			name:    "empty user id",
			subject: "FJ.DAEMON.RPC.JWT..ISSUE",
		},
		{
			name:    "wrong verb",
			subject: "FJ.DAEMON.RPC.JWT.UDUMMYUSERPUBLICKEY.GET",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, ok := daemon.ParseIssueJWTSubject(tt.subject)
			require.False(t, ok)
		})
	}
}
