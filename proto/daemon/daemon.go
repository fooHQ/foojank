// Package daemon provides functions for marshaling and unmarshaling messages.
package daemon

import (
	"bytes"
	"errors"
	"io"
	"sort"
	"strings"

	"github.com/dtn7/cboring"
)

var (
	// ErrUnknownType is returned by Marshal when the given value is not a
	// known message type.
	ErrUnknownType = errors.New("unknown message type")
	// ErrUnknownTag is returned by Unmarshal when the encoded type tag does
	// not correspond to a known message type.
	ErrUnknownTag = errors.New("unknown message tag")
)

// Payload type tags used to discriminate the message type on the wire.
const (
	tagCreateUserRequest uint64 = iota + 1
	tagCreateUserResponse
	tagGetUserRequest
	tagGetUserResponse
	tagListUsersRequest
	tagListUsersResponse
	tagIssueJWTRequest
	tagIssueJWTResponse
	tagCreateAgentRequest
	tagCreateAgentResponse
	tagGetAgentRequest
	tagGetAgentResponse
	tagListAgentsRequest
	tagListAgentsResponse
	tagCreateGatewayRequest
	tagCreateGatewayResponse
	tagGetGatewayRequest
	tagGetGatewayResponse
	tagListGatewaysRequest
	tagListGatewaysResponse
	tagCreateRoleRequest
	tagCreateRoleResponse
	tagGetRoleRequest
	tagGetRoleResponse
	tagListRolesRequest
	tagListRolesResponse
	tagDeleteRoleRequest
	tagDeleteRoleResponse
	tagUpdateUserRequest
	tagUpdateUserResponse
	tagJobStartedRequest
	tagJobCancelledRequest
	tagJobStatusRequest
	tagUpdateJobResponse
	tagCreateJobRequest
	tagCreateJobResponse
	tagGetJobRequest
	tagGetJobResponse
	tagListJobsRequest
	tagListJobsResponse
	tagDeleteAgentRequest
	tagDeleteAgentResponse
	tagDeleteUserRequest
	tagDeleteUserResponse
	tagDeleteGatewayRequest
	tagDeleteGatewayResponse
	tagDeleteJobRequest
	tagDeleteJobResponse
	tagCancelJobRequest
	tagCancelJobResponse
	tagGetJobOutputRequest
	tagGetJobOutputResponse
	tagGetCommandRequest
	tagGetCommandResponse
	tagListCommandsRequest
	tagListCommandsResponse
	tagListAuditRequest
	tagListAuditResponse
	tagHealthCheckRequest
	tagHealthCheckResponse
	tagCreateAdapterRequest
	tagCreateAdapterResponse
	tagGetAdapterRequest
	tagGetAdapterResponse
	tagListAdaptersRequest
	tagListAdaptersResponse
	tagDeleteAdapterRequest
	tagDeleteAdapterResponse
)

// Marshal serializes the given message into a CBOR-encoded byte slice. It
// accepts either a value or a pointer of a known message type.
//
// The message is encoded as a CBOR array of two elements:
//
//	[type tag (uint), payload]
func Marshal(message any) ([]byte, error) {
	var tag uint64
	var payload cboring.CborMarshaler

	switch v := message.(type) {
	case CreateUserRequest:
		tag, payload = tagCreateUserRequest, &v
	case *CreateUserRequest:
		tag, payload = tagCreateUserRequest, v
	case CreateUserResponse:
		tag, payload = tagCreateUserResponse, &v
	case *CreateUserResponse:
		tag, payload = tagCreateUserResponse, v
	case GetUserRequest:
		tag, payload = tagGetUserRequest, &v
	case *GetUserRequest:
		tag, payload = tagGetUserRequest, v
	case GetUserResponse:
		tag, payload = tagGetUserResponse, &v
	case *GetUserResponse:
		tag, payload = tagGetUserResponse, v
	case ListUsersRequest:
		tag, payload = tagListUsersRequest, &v
	case *ListUsersRequest:
		tag, payload = tagListUsersRequest, v
	case ListUsersResponse:
		tag, payload = tagListUsersResponse, &v
	case *ListUsersResponse:
		tag, payload = tagListUsersResponse, v
	case IssueJWTRequest:
		tag, payload = tagIssueJWTRequest, &v
	case *IssueJWTRequest:
		tag, payload = tagIssueJWTRequest, v
	case IssueJWTResponse:
		tag, payload = tagIssueJWTResponse, &v
	case *IssueJWTResponse:
		tag, payload = tagIssueJWTResponse, v
	case CreateAgentRequest:
		tag, payload = tagCreateAgentRequest, &v
	case *CreateAgentRequest:
		tag, payload = tagCreateAgentRequest, v
	case CreateAgentResponse:
		tag, payload = tagCreateAgentResponse, &v
	case *CreateAgentResponse:
		tag, payload = tagCreateAgentResponse, v
	case GetAgentRequest:
		tag, payload = tagGetAgentRequest, &v
	case *GetAgentRequest:
		tag, payload = tagGetAgentRequest, v
	case GetAgentResponse:
		tag, payload = tagGetAgentResponse, &v
	case *GetAgentResponse:
		tag, payload = tagGetAgentResponse, v
	case ListAgentsRequest:
		tag, payload = tagListAgentsRequest, &v
	case *ListAgentsRequest:
		tag, payload = tagListAgentsRequest, v
	case ListAgentsResponse:
		tag, payload = tagListAgentsResponse, &v
	case *ListAgentsResponse:
		tag, payload = tagListAgentsResponse, v
	case CreateGatewayRequest:
		tag, payload = tagCreateGatewayRequest, &v
	case *CreateGatewayRequest:
		tag, payload = tagCreateGatewayRequest, v
	case CreateGatewayResponse:
		tag, payload = tagCreateGatewayResponse, &v
	case *CreateGatewayResponse:
		tag, payload = tagCreateGatewayResponse, v
	case GetGatewayRequest:
		tag, payload = tagGetGatewayRequest, &v
	case *GetGatewayRequest:
		tag, payload = tagGetGatewayRequest, v
	case GetGatewayResponse:
		tag, payload = tagGetGatewayResponse, &v
	case *GetGatewayResponse:
		tag, payload = tagGetGatewayResponse, v
	case ListGatewaysRequest:
		tag, payload = tagListGatewaysRequest, &v
	case *ListGatewaysRequest:
		tag, payload = tagListGatewaysRequest, v
	case ListGatewaysResponse:
		tag, payload = tagListGatewaysResponse, &v
	case *ListGatewaysResponse:
		tag, payload = tagListGatewaysResponse, v
	case CreateRoleRequest:
		tag, payload = tagCreateRoleRequest, &v
	case *CreateRoleRequest:
		tag, payload = tagCreateRoleRequest, v
	case CreateRoleResponse:
		tag, payload = tagCreateRoleResponse, &v
	case *CreateRoleResponse:
		tag, payload = tagCreateRoleResponse, v
	case GetRoleRequest:
		tag, payload = tagGetRoleRequest, &v
	case *GetRoleRequest:
		tag, payload = tagGetRoleRequest, v
	case GetRoleResponse:
		tag, payload = tagGetRoleResponse, &v
	case *GetRoleResponse:
		tag, payload = tagGetRoleResponse, v
	case ListRolesRequest:
		tag, payload = tagListRolesRequest, &v
	case *ListRolesRequest:
		tag, payload = tagListRolesRequest, v
	case ListRolesResponse:
		tag, payload = tagListRolesResponse, &v
	case *ListRolesResponse:
		tag, payload = tagListRolesResponse, v
	case DeleteRoleRequest:
		tag, payload = tagDeleteRoleRequest, &v
	case *DeleteRoleRequest:
		tag, payload = tagDeleteRoleRequest, v
	case DeleteRoleResponse:
		tag, payload = tagDeleteRoleResponse, &v
	case *DeleteRoleResponse:
		tag, payload = tagDeleteRoleResponse, v
	case UpdateUserRequest:
		tag, payload = tagUpdateUserRequest, &v
	case *UpdateUserRequest:
		tag, payload = tagUpdateUserRequest, v
	case UpdateUserResponse:
		tag, payload = tagUpdateUserResponse, &v
	case *UpdateUserResponse:
		tag, payload = tagUpdateUserResponse, v
	case JobStartedRequest:
		tag, payload = tagJobStartedRequest, &v
	case *JobStartedRequest:
		tag, payload = tagJobStartedRequest, v
	case JobCancelledRequest:
		tag, payload = tagJobCancelledRequest, &v
	case *JobCancelledRequest:
		tag, payload = tagJobCancelledRequest, v
	case JobStatusRequest:
		tag, payload = tagJobStatusRequest, &v
	case *JobStatusRequest:
		tag, payload = tagJobStatusRequest, v
	case UpdateJobResponse:
		tag, payload = tagUpdateJobResponse, &v
	case *UpdateJobResponse:
		tag, payload = tagUpdateJobResponse, v
	case CreateJobRequest:
		tag, payload = tagCreateJobRequest, &v
	case *CreateJobRequest:
		tag, payload = tagCreateJobRequest, v
	case CreateJobResponse:
		tag, payload = tagCreateJobResponse, &v
	case *CreateJobResponse:
		tag, payload = tagCreateJobResponse, v
	case GetJobRequest:
		tag, payload = tagGetJobRequest, &v
	case *GetJobRequest:
		tag, payload = tagGetJobRequest, v
	case GetJobResponse:
		tag, payload = tagGetJobResponse, &v
	case *GetJobResponse:
		tag, payload = tagGetJobResponse, v
	case ListJobsRequest:
		tag, payload = tagListJobsRequest, &v
	case *ListJobsRequest:
		tag, payload = tagListJobsRequest, v
	case ListJobsResponse:
		tag, payload = tagListJobsResponse, &v
	case *ListJobsResponse:
		tag, payload = tagListJobsResponse, v
	case DeleteAgentRequest:
		tag, payload = tagDeleteAgentRequest, &v
	case *DeleteAgentRequest:
		tag, payload = tagDeleteAgentRequest, v
	case DeleteAgentResponse:
		tag, payload = tagDeleteAgentResponse, &v
	case *DeleteAgentResponse:
		tag, payload = tagDeleteAgentResponse, v
	case DeleteUserRequest:
		tag, payload = tagDeleteUserRequest, &v
	case *DeleteUserRequest:
		tag, payload = tagDeleteUserRequest, v
	case DeleteUserResponse:
		tag, payload = tagDeleteUserResponse, &v
	case *DeleteUserResponse:
		tag, payload = tagDeleteUserResponse, v
	case DeleteGatewayRequest:
		tag, payload = tagDeleteGatewayRequest, &v
	case *DeleteGatewayRequest:
		tag, payload = tagDeleteGatewayRequest, v
	case DeleteGatewayResponse:
		tag, payload = tagDeleteGatewayResponse, &v
	case *DeleteGatewayResponse:
		tag, payload = tagDeleteGatewayResponse, v
	case DeleteJobRequest:
		tag, payload = tagDeleteJobRequest, &v
	case *DeleteJobRequest:
		tag, payload = tagDeleteJobRequest, v
	case DeleteJobResponse:
		tag, payload = tagDeleteJobResponse, &v
	case *DeleteJobResponse:
		tag, payload = tagDeleteJobResponse, v
	case CancelJobRequest:
		tag, payload = tagCancelJobRequest, &v
	case *CancelJobRequest:
		tag, payload = tagCancelJobRequest, v
	case CancelJobResponse:
		tag, payload = tagCancelJobResponse, &v
	case *CancelJobResponse:
		tag, payload = tagCancelJobResponse, v
	case GetJobOutputRequest:
		tag, payload = tagGetJobOutputRequest, &v
	case *GetJobOutputRequest:
		tag, payload = tagGetJobOutputRequest, v
	case GetJobOutputResponse:
		tag, payload = tagGetJobOutputResponse, &v
	case *GetJobOutputResponse:
		tag, payload = tagGetJobOutputResponse, v
	case GetCommandRequest:
		tag, payload = tagGetCommandRequest, &v
	case *GetCommandRequest:
		tag, payload = tagGetCommandRequest, v
	case GetCommandResponse:
		tag, payload = tagGetCommandResponse, &v
	case *GetCommandResponse:
		tag, payload = tagGetCommandResponse, v
	case ListCommandsRequest:
		tag, payload = tagListCommandsRequest, &v
	case *ListCommandsRequest:
		tag, payload = tagListCommandsRequest, v
	case ListCommandsResponse:
		tag, payload = tagListCommandsResponse, &v
	case *ListCommandsResponse:
		tag, payload = tagListCommandsResponse, v
	case ListAuditRequest:
		tag, payload = tagListAuditRequest, &v
	case *ListAuditRequest:
		tag, payload = tagListAuditRequest, v
	case ListAuditResponse:
		tag, payload = tagListAuditResponse, &v
	case *ListAuditResponse:
		tag, payload = tagListAuditResponse, v
	case HealthCheckRequest:
		tag, payload = tagHealthCheckRequest, &v
	case *HealthCheckRequest:
		tag, payload = tagHealthCheckRequest, v
	case HealthCheckResponse:
		tag, payload = tagHealthCheckResponse, &v
	case *HealthCheckResponse:
		tag, payload = tagHealthCheckResponse, v
	case CreateAdapterRequest:
		tag, payload = tagCreateAdapterRequest, &v
	case *CreateAdapterRequest:
		tag, payload = tagCreateAdapterRequest, v
	case CreateAdapterResponse:
		tag, payload = tagCreateAdapterResponse, &v
	case *CreateAdapterResponse:
		tag, payload = tagCreateAdapterResponse, v
	case GetAdapterRequest:
		tag, payload = tagGetAdapterRequest, &v
	case *GetAdapterRequest:
		tag, payload = tagGetAdapterRequest, v
	case GetAdapterResponse:
		tag, payload = tagGetAdapterResponse, &v
	case *GetAdapterResponse:
		tag, payload = tagGetAdapterResponse, v
	case ListAdaptersRequest:
		tag, payload = tagListAdaptersRequest, &v
	case *ListAdaptersRequest:
		tag, payload = tagListAdaptersRequest, v
	case ListAdaptersResponse:
		tag, payload = tagListAdaptersResponse, &v
	case *ListAdaptersResponse:
		tag, payload = tagListAdaptersResponse, v
	case DeleteAdapterRequest:
		tag, payload = tagDeleteAdapterRequest, &v
	case *DeleteAdapterRequest:
		tag, payload = tagDeleteAdapterRequest, v
	case DeleteAdapterResponse:
		tag, payload = tagDeleteAdapterResponse, &v
	case *DeleteAdapterResponse:
		tag, payload = tagDeleteAdapterResponse, v
	default:
		return nil, ErrUnknownType
	}

	var buf bytes.Buffer

	err := cboring.WriteArrayLength(2, &buf)
	if err != nil {
		return nil, err
	}

	err = cboring.WriteUInt(tag, &buf)
	if err != nil {
		return nil, err
	}

	err = payload.MarshalCbor(&buf)
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// Unmarshal deserializes the given CBOR-encoded byte slice into a message.
// The returned value can be type-asserted to the specific message type.
func Unmarshal(b []byte) (any, error) {
	r := bytes.NewReader(b)

	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return nil, err
	}
	if l != 2 {
		return nil, errors.New("invalid message array length")
	}

	tag, err := cboring.ReadUInt(r)
	if err != nil {
		return nil, err
	}

	var payload any
	switch tag {
	case tagCreateUserRequest:
		var m CreateUserRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagCreateUserResponse:
		var m CreateUserResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagGetUserRequest:
		var m GetUserRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagGetUserResponse:
		var m GetUserResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagListUsersRequest:
		var m ListUsersRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagListUsersResponse:
		var m ListUsersResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagIssueJWTRequest:
		var m IssueJWTRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagIssueJWTResponse:
		var m IssueJWTResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagCreateAgentRequest:
		var m CreateAgentRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagCreateAgentResponse:
		var m CreateAgentResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagGetAgentRequest:
		var m GetAgentRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagGetAgentResponse:
		var m GetAgentResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagListAgentsRequest:
		var m ListAgentsRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagListAgentsResponse:
		var m ListAgentsResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagCreateGatewayRequest:
		var m CreateGatewayRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagCreateGatewayResponse:
		var m CreateGatewayResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagGetGatewayRequest:
		var m GetGatewayRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagGetGatewayResponse:
		var m GetGatewayResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagListGatewaysRequest:
		var m ListGatewaysRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagListGatewaysResponse:
		var m ListGatewaysResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagCreateRoleRequest:
		var m CreateRoleRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagCreateRoleResponse:
		var m CreateRoleResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagGetRoleRequest:
		var m GetRoleRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagGetRoleResponse:
		var m GetRoleResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagListRolesRequest:
		var m ListRolesRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagListRolesResponse:
		var m ListRolesResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagDeleteRoleRequest:
		var m DeleteRoleRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagDeleteRoleResponse:
		var m DeleteRoleResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagUpdateUserRequest:
		var m UpdateUserRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagUpdateUserResponse:
		var m UpdateUserResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagJobStartedRequest:
		var m JobStartedRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagJobCancelledRequest:
		var m JobCancelledRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagJobStatusRequest:
		var m JobStatusRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagUpdateJobResponse:
		var m UpdateJobResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagCreateJobRequest:
		var m CreateJobRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagCreateJobResponse:
		var m CreateJobResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagGetJobRequest:
		var m GetJobRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagGetJobResponse:
		var m GetJobResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagListJobsRequest:
		var m ListJobsRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagListJobsResponse:
		var m ListJobsResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagDeleteAgentRequest:
		var m DeleteAgentRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagDeleteAgentResponse:
		var m DeleteAgentResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagDeleteUserRequest:
		var m DeleteUserRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagDeleteUserResponse:
		var m DeleteUserResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagDeleteGatewayRequest:
		var m DeleteGatewayRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagDeleteGatewayResponse:
		var m DeleteGatewayResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagDeleteJobRequest:
		var m DeleteJobRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagDeleteJobResponse:
		var m DeleteJobResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagCancelJobRequest:
		var m CancelJobRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagCancelJobResponse:
		var m CancelJobResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagGetJobOutputRequest:
		var m GetJobOutputRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagGetJobOutputResponse:
		var m GetJobOutputResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagGetCommandRequest:
		var m GetCommandRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagGetCommandResponse:
		var m GetCommandResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagListCommandsRequest:
		var m ListCommandsRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagListCommandsResponse:
		var m ListCommandsResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagListAuditRequest:
		var m ListAuditRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagListAuditResponse:
		var m ListAuditResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagHealthCheckRequest:
		var m HealthCheckRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagHealthCheckResponse:
		var m HealthCheckResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagCreateAdapterRequest:
		var m CreateAdapterRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagCreateAdapterResponse:
		var m CreateAdapterResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagGetAdapterRequest:
		var m GetAdapterRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagGetAdapterResponse:
		var m GetAdapterResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagListAdaptersRequest:
		var m ListAdaptersRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagListAdaptersResponse:
		var m ListAdaptersResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagDeleteAdapterRequest:
		var m DeleteAdapterRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagDeleteAdapterResponse:
		var m DeleteAdapterResponse
		err = m.UnmarshalCbor(r)
		payload = m
	default:
		return nil, ErrUnknownTag
	}
	if err != nil {
		return nil, err
	}

	if r.Len() != 0 {
		return nil, errors.New("unexpected trailing bytes")
	}

	return payload, nil
}

// CreateUserSubject returns the NATS subject for creating a user.
func CreateUserSubject() string {
	return "FJ.DAEMON.RPC.USER.CREATE"
}

// GetUserSubject returns the NATS subject for retrieving a user.
func GetUserSubject() string {
	return "FJ.DAEMON.RPC.USER.GET"
}

// ListUsersSubject returns the NATS subject for listing users.
func ListUsersSubject() string {
	return "FJ.DAEMON.RPC.USER.LIST"
}

// UpdateUserSubject returns the NATS subject for updating a user.
func UpdateUserSubject() string {
	return "FJ.DAEMON.RPC.USER.UPDATE"
}

// DeleteUserSubject returns the NATS subject for deleting a user.
func DeleteUserSubject() string {
	return "FJ.DAEMON.RPC.USER.DELETE"
}

// IssueJWTSubject returns the NATS subject for issuing a JWT for the given user.
func IssueJWTSubject(userID string) string {
	return "FJ.DAEMON.RPC.JWT." + userID + ".ISSUE"
}

// CreateAgentSubject returns the NATS subject for creating an agent.
func CreateAgentSubject() string {
	return "FJ.DAEMON.RPC.AGENT.CREATE"
}

// GetAgentSubject returns the NATS subject for retrieving an agent.
func GetAgentSubject() string {
	return "FJ.DAEMON.RPC.AGENT.GET"
}

// ListAgentsSubject returns the NATS subject for listing agents.
func ListAgentsSubject() string {
	return "FJ.DAEMON.RPC.AGENT.LIST"
}

// DeleteAgentSubject returns the NATS subject for deleting an agent.
func DeleteAgentSubject() string {
	return "FJ.DAEMON.RPC.AGENT.DELETE"
}

// CreateGatewaySubject returns the NATS subject for creating a gateway.
func CreateGatewaySubject() string {
	return "FJ.DAEMON.RPC.GATEWAY.CREATE"
}

// GetGatewaySubject returns the NATS subject for retrieving a gateway.
func GetGatewaySubject() string {
	return "FJ.DAEMON.RPC.GATEWAY.GET"
}

// ListGatewaysSubject returns the NATS subject for listing gateways.
func ListGatewaysSubject() string {
	return "FJ.DAEMON.RPC.GATEWAY.LIST"
}

// DeleteGatewaySubject returns the NATS subject for deleting a gateway.
func DeleteGatewaySubject() string {
	return "FJ.DAEMON.RPC.GATEWAY.DELETE"
}

// CreateRoleSubject returns the NATS subject for creating a role.
func CreateRoleSubject() string {
	return "FJ.DAEMON.RPC.ROLE.CREATE"
}

// GetRoleSubject returns the NATS subject for retrieving a role.
func GetRoleSubject() string {
	return "FJ.DAEMON.RPC.ROLE.GET"
}

// ListRolesSubject returns the NATS subject for listing roles.
func ListRolesSubject() string {
	return "FJ.DAEMON.RPC.ROLE.LIST"
}

// DeleteRoleSubject returns the NATS subject for deleting a role.
func DeleteRoleSubject() string {
	return "FJ.DAEMON.RPC.ROLE.DELETE"
}

// UpdateJobSubject returns the NATS subject for reporting a job's status.
func UpdateJobSubject() string {
	return "FJ.DAEMON.RPC.JOB.UPDATE"
}

// CreateJobSubject returns the NATS subject for creating a job.
func CreateJobSubject() string {
	return "FJ.DAEMON.RPC.JOB.CREATE"
}

// GetJobSubject returns the NATS subject for retrieving a job.
func GetJobSubject() string {
	return "FJ.DAEMON.RPC.JOB.GET"
}

// ListJobsSubject returns the NATS subject for listing jobs.
func ListJobsSubject() string {
	return "FJ.DAEMON.RPC.JOB.LIST"
}

// DeleteJobSubject returns the NATS subject for deleting a job.
func DeleteJobSubject() string {
	return "FJ.DAEMON.RPC.JOB.DELETE"
}

// CancelJobSubject returns the NATS subject for cancelling a job.
func CancelJobSubject() string {
	return "FJ.DAEMON.RPC.JOB.CANCEL"
}

// GetJobOutputSubject returns the NATS subject for reading a job's output.
func GetJobOutputSubject() string {
	return "FJ.DAEMON.RPC.JOB.OUTPUT"
}

// GetCommandSubject returns the NATS subject for retrieving an agent command.
func GetCommandSubject() string {
	return "FJ.DAEMON.RPC.COMMAND.GET"
}

// ListCommandsSubject returns the NATS subject for listing an agent's commands.
func ListCommandsSubject() string {
	return "FJ.DAEMON.RPC.COMMAND.LIST"
}

// ListAuditSubject returns the NATS subject for listing audit records.
func ListAuditSubject() string {
	return "FJ.DAEMON.RPC.AUDIT.LIST"
}

// HealthCheckSubject returns the NATS subject for checking daemon health.
func HealthCheckSubject() string {
	return "FJ.DAEMON.RPC.HEALTH.CHECK"
}

// CreateAdapterSubject returns the NATS subject for creating an adapter.
func CreateAdapterSubject() string {
	return "FJ.DAEMON.RPC.ADAPTER.CREATE"
}

// GetAdapterSubject returns the NATS subject for retrieving an adapter.
func GetAdapterSubject() string {
	return "FJ.DAEMON.RPC.ADAPTER.GET"
}

// ListAdaptersSubject returns the NATS subject for listing adapters.
func ListAdaptersSubject() string {
	return "FJ.DAEMON.RPC.ADAPTER.LIST"
}

// DeleteAdapterSubject returns the NATS subject for deleting an adapter.
func DeleteAdapterSubject() string {
	return "FJ.DAEMON.RPC.ADAPTER.DELETE"
}

// ParseIssueJWTSubject extracts the user ID from an issue-JWT subject. It
// reports false for subjects that do not match the issue-JWT layout.
func ParseIssueJWTSubject(subject string) (userID string, ok bool) {
	parts := strings.Split(subject, ".")
	if len(parts) != 6 ||
		parts[0] != "FJ" ||
		parts[1] != "DAEMON" ||
		parts[2] != "RPC" ||
		parts[3] != "JWT" ||
		parts[5] != "ISSUE" ||
		parts[4] == "" {
		return "", false
	}
	return parts[4], true
}

// writeStringSlice writes a slice of strings as a definite-length CBOR array.
func writeStringSlice(ss []string, w io.Writer) error {
	err := cboring.WriteArrayLength(uint64(len(ss)), w)
	if err != nil {
		return err
	}

	for _, s := range ss {
		err := cboring.WriteTextString(s, w)
		if err != nil {
			return err
		}
	}

	return nil
}

// readStringSlice reads a definite-length CBOR array of strings. An empty
// array is decoded as a nil slice.
func readStringSlice(r io.Reader) ([]string, error) {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return nil, err
	}

	if l == 0 {
		return nil, nil
	}

	ss := make([]string, l)
	for i := range ss {
		s, err := cboring.ReadTextString(r)
		if err != nil {
			return nil, err
		}
		ss[i] = s
	}

	return ss, nil
}

// writeUserSlice writes a slice of users as a definite-length CBOR array.
// Each user is encoded with User.MarshalCbor.
func writeUserSlice(users []User, w io.Writer) error {
	err := cboring.WriteArrayLength(uint64(len(users)), w)
	if err != nil {
		return err
	}

	for i := range users {
		err := users[i].MarshalCbor(w)
		if err != nil {
			return err
		}
	}

	return nil
}

// readUserSlice reads a definite-length CBOR array of users. An empty array
// is decoded as a nil slice.
func readUserSlice(r io.Reader) ([]User, error) {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return nil, err
	}

	if l == 0 {
		return nil, nil
	}

	users := make([]User, l)
	for i := range users {
		err := users[i].UnmarshalCbor(r)
		if err != nil {
			return nil, err
		}
	}

	return users, nil
}

// writeAgentSlice writes a slice of agents as a definite-length CBOR array.
// Each agent is encoded with Agent.MarshalCbor.
func writeAgentSlice(agents []Agent, w io.Writer) error {
	err := cboring.WriteArrayLength(uint64(len(agents)), w)
	if err != nil {
		return err
	}

	for i := range agents {
		err := agents[i].MarshalCbor(w)
		if err != nil {
			return err
		}
	}

	return nil
}

// readAgentSlice reads a definite-length CBOR array of agents. An empty array
// is decoded as a nil slice.
func readAgentSlice(r io.Reader) ([]Agent, error) {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return nil, err
	}

	if l == 0 {
		return nil, nil
	}

	agents := make([]Agent, l)
	for i := range agents {
		err := agents[i].UnmarshalCbor(r)
		if err != nil {
			return nil, err
		}
	}

	return agents, nil
}

// writeGatewaySlice writes a slice of gateways as a definite-length CBOR array.
// Each gateway is encoded with Gateway.MarshalCbor.
func writeGatewaySlice(gateways []Gateway, w io.Writer) error {
	err := cboring.WriteArrayLength(uint64(len(gateways)), w)
	if err != nil {
		return err
	}

	for i := range gateways {
		err := gateways[i].MarshalCbor(w)
		if err != nil {
			return err
		}
	}

	return nil
}

// readGatewaySlice reads a definite-length CBOR array of gateways. An empty
// array is decoded as a nil slice.
func readGatewaySlice(r io.Reader) ([]Gateway, error) {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return nil, err
	}

	if l == 0 {
		return nil, nil
	}

	gateways := make([]Gateway, l)
	for i := range gateways {
		err := gateways[i].UnmarshalCbor(r)
		if err != nil {
			return nil, err
		}
	}

	return gateways, nil
}

// writeRoleSlice writes a slice of roles as a definite-length CBOR array.
// Each role is encoded with Role.MarshalCbor.
func writeRoleSlice(roles []Role, w io.Writer) error {
	err := cboring.WriteArrayLength(uint64(len(roles)), w)
	if err != nil {
		return err
	}

	for i := range roles {
		err := roles[i].MarshalCbor(w)
		if err != nil {
			return err
		}
	}

	return nil
}

// readRoleSlice reads a definite-length CBOR array of roles. An empty array
// is decoded as a nil slice.
func readRoleSlice(r io.Reader) ([]Role, error) {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return nil, err
	}

	if l == 0 {
		return nil, nil
	}

	roles := make([]Role, l)
	for i := range roles {
		err := roles[i].UnmarshalCbor(r)
		if err != nil {
			return nil, err
		}
	}

	return roles, nil
}

// writeJobSlice writes a slice of jobs as a definite-length CBOR array.
// Each job is encoded with Job.MarshalCbor.
func writeJobSlice(jobs []Job, w io.Writer) error {
	err := cboring.WriteArrayLength(uint64(len(jobs)), w)
	if err != nil {
		return err
	}

	for i := range jobs {
		err := jobs[i].MarshalCbor(w)
		if err != nil {
			return err
		}
	}

	return nil
}

// readJobSlice reads a definite-length CBOR array of jobs. An empty array
// is decoded as a nil slice.
func readJobSlice(r io.Reader) ([]Job, error) {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return nil, err
	}

	if l == 0 {
		return nil, nil
	}

	jobs := make([]Job, l)
	for i := range jobs {
		err := jobs[i].UnmarshalCbor(r)
		if err != nil {
			return nil, err
		}
	}

	return jobs, nil
}

// writeEventSlice writes a slice of events as a definite-length CBOR array.
// Each event is encoded with Event.MarshalCbor.
func writeEventSlice(events []Event, w io.Writer) error {
	err := cboring.WriteArrayLength(uint64(len(events)), w)
	if err != nil {
		return err
	}

	for i := range events {
		err := events[i].MarshalCbor(w)
		if err != nil {
			return err
		}
	}

	return nil
}

// readEventSlice reads a definite-length CBOR array of events. An empty array
// is decoded as a nil slice.
func readEventSlice(r io.Reader) ([]Event, error) {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return nil, err
	}

	if l == 0 {
		return nil, nil
	}

	events := make([]Event, l)
	for i := range events {
		err := events[i].UnmarshalCbor(r)
		if err != nil {
			return nil, err
		}
	}

	return events, nil
}

// writeStringMap writes a map of strings as a definite-length CBOR map. Keys
// are written in sorted order for deterministic output.
func writeStringMap(m map[string]string, w io.Writer) error {
	err := cboring.WriteMapPairLength(uint64(len(m)), w)
	if err != nil {
		return err
	}

	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		err := cboring.WriteTextString(k, w)
		if err != nil {
			return err
		}
		err = cboring.WriteTextString(m[k], w)
		if err != nil {
			return err
		}
	}

	return nil
}

// readStringMap reads a definite-length CBOR map of strings. An empty map is
// decoded as a nil map.
func readStringMap(r io.Reader) (map[string]string, error) {
	l, err := cboring.ReadMapPairLength(r)
	if err != nil {
		return nil, err
	}

	if l == 0 {
		return nil, nil
	}

	m := make(map[string]string, l)
	for range l {
		k, err := cboring.ReadTextString(r)
		if err != nil {
			return nil, err
		}

		v, err := cboring.ReadTextString(r)
		if err != nil {
			return nil, err
		}

		m[k] = v
	}

	return m, nil
}

// writeError writes an error as a CBOR text string. A nil error is encoded as
// an empty string.
func writeError(e error, w io.Writer) error {
	var msg string
	if e != nil {
		msg = e.Error()
	}
	return cboring.WriteTextString(msg, w)
}

// readError reads an error from a CBOR text string. An empty string is decoded
// as a nil error.
func readError(r io.Reader) (error, error) {
	msg, err := cboring.ReadTextString(r)
	if err != nil {
		return nil, err
	}

	if msg == "" {
		return nil, nil
	}

	return errors.New(msg), nil
}
