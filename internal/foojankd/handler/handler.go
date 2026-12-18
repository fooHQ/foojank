package handler

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"
	"time"

	"github.com/nats-io/jwt/v2"
	"github.com/nats-io/nkeys"
	"github.com/nats-io/nuid"

	"github.com/foohq/foojank/clients/gateway"
	"github.com/foohq/foojank/internal/auth"
	"github.com/foohq/foojank/internal/directory"
	"github.com/foohq/foojank/internal/log"
	"github.com/foohq/foojank/internal/privilege"
	protogw "github.com/foohq/foojank/proto/gateway"

	"github.com/foohq/foojank/internal/message"
	protodaemon "github.com/foohq/foojank/proto/daemon"
	protoinbox "github.com/foohq/foojank/proto/inbox"
)

type Config struct {
	Gateway          *gateway.Client
	AgentDirectory   *directory.AgentDirectory
	GatewayDirectory *directory.GatewayDirectory
	AdapterDirectory *directory.AdapterDirectory
	UserDirectory    *directory.UserDirectory
	RoleDirectory    *directory.RoleDirectory
	JobDirectory     *directory.JobDirectory
	AccountKey       nkeys.KeyPair
}

type Handler struct {
	conf   Config
	logger *log.Logger
}

func New(logger *log.Logger, conf Config) *Handler {
	return &Handler{
		conf:   conf,
		logger: logger,
	}
}

func (h *Handler) Match(msg message.Msg) (func(context.Context) message.Msg, bool) {
	routes := map[string]adapterFn{
		protodaemon.CreateUserSubject(): adapter(h.CreateUser),
		protodaemon.GetUserSubject():    adapter(h.GetUser),
		protodaemon.ListUsersSubject():  adapter(h.ListUsers),
		protodaemon.UpdateUserSubject(): adapter(h.UpdateUser),
		protodaemon.DeleteUserSubject(): adapter(h.DeleteUser),

		protodaemon.CreateAgentSubject():  adapter(h.CreateAgent),
		protodaemon.GetAgentSubject():     adapter(h.GetAgent),
		protodaemon.ListAgentsSubject():   adapter(h.ListAgents),
		protodaemon.DeleteAgentSubject():  adapter(h.DeleteAgent),
		protodaemon.GetCommandSubject():   adapter(h.GetCommand),
		protodaemon.ListCommandsSubject(): adapter(h.ListCommands),

		protodaemon.CreateGatewaySubject(): adapter(h.CreateGateway),
		protodaemon.GetGatewaySubject():    adapter(h.GetGateway),
		protodaemon.ListGatewaysSubject():  adapter(h.ListGateways),
		protodaemon.DeleteGatewaySubject(): adapter(h.DeleteGateway),

		protodaemon.CreateAdapterSubject(): adapter(h.CreateAdapter),
		protodaemon.GetAdapterSubject():    adapter(h.GetAdapter),
		protodaemon.ListAdaptersSubject():  adapter(h.ListAdapters),
		protodaemon.DeleteAdapterSubject(): adapter(h.DeleteAdapter),

		protodaemon.CreateRoleSubject(): adapter(h.CreateRole),
		protodaemon.GetRoleSubject():    adapter(h.GetRole),
		protodaemon.ListRolesSubject():  adapter(h.ListRoles),
		protodaemon.DeleteRoleSubject(): adapter(h.DeleteRole),

		protodaemon.CreateJobSubject():    adapter(h.CreateJob),
		protodaemon.GetJobSubject():       adapter(h.GetJob),
		protodaemon.ListJobsSubject():     adapter(h.ListJobs),
		protodaemon.DeleteJobSubject():    adapter(h.DeleteJob),
		protodaemon.CancelJobSubject():    adapter(h.CancelJob),
		protodaemon.GetJobOutputSubject(): adapter(h.GetJobOutput),

		protodaemon.HealthCheckSubject(): adapter(h.CheckHealth),

		protodaemon.IssueJWTSubject("<user>"): adapter(h.IssueJWT),
	}
	for route, handler := range routes {
		params, ok := match(route, msg.Subject())
		if !ok {
			continue
		}
		return func(ctx context.Context) message.Msg {
			v := handler(ctx, params, msg.Data())
			return Message{
				msg:     msg,
				subject: msg.ReplySubject(),
				data:    v,
			}
		}, true
	}
	h.logger.WarnContext(context.Background(), "Cannot match message with subject %q to route", msg.Subject())
	return nil, false
}

func (h *Handler) CreateUser(ctx context.Context, params map[string]string, req protodaemon.CreateUserRequest) protodaemon.CreateUserResponse {
	err := ValidateCreateUserRequest(req)
	if err != nil {
		return protodaemon.CreateUserResponse{
			Error: err,
		}
	}

	userID := req.PublicKey
	userName := req.Name
	userDesc := req.Description

	userPrivs, err := privilege.ParsePrivileges(req.Privileges)
	if err != nil {
		return protodaemon.CreateUserResponse{
			Error: err,
		}
	}

	userPerms, err := newRefreshTokenPermissions(userID)
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot create client permissions: %v", err)
		return protodaemon.CreateUserResponse{
			Error: err,
		}
	}

	userClaims := jwt.NewUserClaims(userID)
	userClaims.Permissions = userPerms

	userJWT, err := userClaims.Encode(h.conf.AccountKey)
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot encode user JWT: %v", err)
		return protodaemon.CreateUserResponse{
			Error: err,
		}
	}

	user, err := h.conf.UserDirectory.Create(ctx, directory.UserDirectoryEntry{
		ID:          userID,
		Name:        userName,
		Description: userDesc,
		JWT:         userJWT,
		Privileges:  privilege.FormatPrivileges(userPrivs.Privileges()),
		CreatedAt:   time.Now().UTC(),
		ExpiresAt:   time.Time{}, // TODO
	})
	if err != nil {
		if errors.Is(err, directory.ErrKeyExists) {
			err = fmt.Errorf("%q already exists", userName)
		}
		h.logger.ErrorContext(ctx, "Cannot create user: %v", err)
		return protodaemon.CreateUserResponse{
			Error: err,
		}
	}

	return protodaemon.CreateUserResponse{
		ID: user.ID,
	}
}

func (h *Handler) GetUser(ctx context.Context, params map[string]string, req protodaemon.GetUserRequest) protodaemon.GetUserResponse {
	err := ValidateGetUserRequest(req)
	if err != nil {
		return protodaemon.GetUserResponse{
			Error: err,
		}
	}

	userRef := req.UserRef

	user, err := h.conf.UserDirectory.Get(ctx, userRef)
	if err != nil {
		if errors.Is(err, directory.ErrKeyNotFound) {
			err = fmt.Errorf("%q not found", userRef)
		}
		return protodaemon.GetUserResponse{
			Error: err,
		}
	}

	return protodaemon.GetUserResponse{
		User: protodaemon.User{
			ID:          user.ID,
			Name:        user.Name,
			Description: user.Description,
			JWT:         user.JWT,
			Privileges:  user.Privileges,
			CreatedAt:   user.CreatedAt.Unix(),
			ExpiresAt:   user.ExpiresAt.Unix(),
		},
	}
}

func (h *Handler) ListUsers(ctx context.Context, params map[string]string, req protodaemon.ListUsersRequest) protodaemon.ListUsersResponse {
	entries, err := h.conf.UserDirectory.List(ctx)
	if err != nil {
		return protodaemon.ListUsersResponse{
			Error: err,
		}
	}

	users := make([]protodaemon.User, len(entries))
	for i := range entries {
		users[i] = protodaemon.User{
			ID:          entries[i].ID,
			Name:        entries[i].Name,
			Description: entries[i].Description,
			CreatedAt:   entries[i].CreatedAt.Unix(),
		}
	}

	return protodaemon.ListUsersResponse{
		Users: users,
	}
}

func (h *Handler) UpdateUser(ctx context.Context, params map[string]string, req protodaemon.UpdateUserRequest) protodaemon.UpdateUserResponse {
	err := ValidateUpdateUserRequest(req)
	if err != nil {
		return protodaemon.UpdateUserResponse{
			Error: err,
		}
	}

	user, err := h.conf.UserDirectory.Get(ctx, req.UserRef)
	if err != nil {
		if errors.Is(err, directory.ErrKeyNotFound) {
			err = fmt.Errorf("%q not found", req.UserRef)
		}
		return protodaemon.UpdateUserResponse{
			Error: err,
		}
	}

	if req.IsDescription {
		user.Description = req.Description
	}

	privs, err := privilege.UpdatePrivileges(user.Privileges, req.SetPrivileges, req.UnsetPrivileges)
	if err != nil {
		return protodaemon.UpdateUserResponse{
			Error: err,
		}
	}

	user.Privileges = privs

	_, err = h.conf.UserDirectory.Update(ctx, user)
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot update user: %v", err)
		return protodaemon.UpdateUserResponse{
			Error: err,
		}
	}

	return protodaemon.UpdateUserResponse{}
}

func (h *Handler) DeleteUser(ctx context.Context, params map[string]string, req protodaemon.DeleteUserRequest) protodaemon.DeleteUserResponse {
	err := ValidateDeleteUserRequest(req)
	if err != nil {
		return protodaemon.DeleteUserResponse{
			Error: err,
		}
	}

	user, err := h.conf.UserDirectory.Get(ctx, req.UserRef)
	if err != nil {
		if errors.Is(err, directory.ErrKeyNotFound) {
			err = fmt.Errorf("%q not found", req.UserRef)
		}
		return protodaemon.DeleteUserResponse{
			Error: err,
		}
	}

	err = h.conf.UserDirectory.Delete(ctx, user)
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot delete user: %v", err)
		return protodaemon.DeleteUserResponse{
			Error: err,
		}
	}

	return protodaemon.DeleteUserResponse{}
}

func (h *Handler) CreateRole(ctx context.Context, params map[string]string, req protodaemon.CreateRoleRequest) protodaemon.CreateRoleResponse {
	err := ValidateCreateRoleRequest(req)
	if err != nil {
		return protodaemon.CreateRoleResponse{
			Error: err,
		}
	}

	roleName := req.Name
	roleDesc := req.Description

	rolePrivs, err := privilege.ParsePrivileges(req.Privileges)
	if err != nil {
		return protodaemon.CreateRoleResponse{
			Error: err,
		}
	}

	_, err = h.conf.RoleDirectory.Create(ctx, directory.RoleDirectoryEntry{
		Name:        roleName,
		Description: roleDesc,
		Privileges:  privilege.FormatPrivileges(rolePrivs.Privileges()),
		CreatedAt:   time.Now().UTC(),
	})
	if err != nil {
		if errors.Is(err, directory.ErrKeyExists) {
			err = fmt.Errorf("%q already exists", roleName)
		}
		h.logger.ErrorContext(ctx, "Cannot create role: %v", err)
		return protodaemon.CreateRoleResponse{
			Error: err,
		}
	}

	return protodaemon.CreateRoleResponse{}
}

func (h *Handler) GetRole(ctx context.Context, params map[string]string, req protodaemon.GetRoleRequest) protodaemon.GetRoleResponse {
	err := ValidateGetRoleRequest(req)
	if err != nil {
		return protodaemon.GetRoleResponse{
			Error: err,
		}
	}

	role, err := h.conf.RoleDirectory.Get(ctx, req.RoleRef)
	if err != nil {
		if errors.Is(err, directory.ErrKeyNotFound) {
			err = fmt.Errorf("%q not found", req.RoleRef)
		}
		return protodaemon.GetRoleResponse{
			Error: err,
		}
	}

	return protodaemon.GetRoleResponse{
		Role: protodaemon.Role{
			Name:        role.Name,
			Description: role.Description,
			Privileges:  role.Privileges,
			CreatedAt:   role.CreatedAt.Unix(),
		},
	}
}

func (h *Handler) ListRoles(ctx context.Context, params map[string]string, req protodaemon.ListRolesRequest) protodaemon.ListRolesResponse {
	entries, err := h.conf.RoleDirectory.List(ctx)
	if err != nil {
		return protodaemon.ListRolesResponse{
			Error: err,
		}
	}

	roles := make([]protodaemon.Role, len(entries))
	for i := range entries {
		roles[i] = protodaemon.Role{
			Name:        entries[i].Name,
			Description: entries[i].Description,
			CreatedAt:   entries[i].CreatedAt.Unix(),
		}
	}

	return protodaemon.ListRolesResponse{
		Roles: roles,
	}
}

func (h *Handler) DeleteRole(ctx context.Context, params map[string]string, req protodaemon.DeleteRoleRequest) protodaemon.DeleteRoleResponse {
	err := ValidateDeleteRoleRequest(req)
	if err != nil {
		return protodaemon.DeleteRoleResponse{
			Error: err,
		}
	}

	role, err := h.conf.RoleDirectory.Get(ctx, req.RoleRef)
	if err != nil {
		if errors.Is(err, directory.ErrKeyNotFound) {
			err = fmt.Errorf("%q not found", req.RoleRef)
		}
		return protodaemon.DeleteRoleResponse{
			Error: err,
		}
	}

	err = h.conf.RoleDirectory.Delete(ctx, role)
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot delete role: %v", err)
		return protodaemon.DeleteRoleResponse{
			Error: err,
		}
	}

	return protodaemon.DeleteRoleResponse{}
}

func (h *Handler) IssueJWT(ctx context.Context, params map[string]string, req protodaemon.IssueJWTRequest) protodaemon.IssueJWTResponse {
	userName := params["user"]

	user, err := h.conf.UserDirectory.Get(ctx, userName)
	if err != nil {
		if errors.Is(err, directory.ErrKeyNotFound) {
			err = fmt.Errorf("%q not found", userName)
		}
		return protodaemon.IssueJWTResponse{
			Error: err,
		}
	}

	userPrivs, err := privilege.ParsePrivileges(user.Privileges)
	if err != nil {
		return protodaemon.IssueJWTResponse{
			Error: err,
		}
	}

	userPerms, err := newClientPermissions(user.ID, userPrivs.Permissions())
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot create client permissions: %v", err)
		return protodaemon.IssueJWTResponse{
			Error: err,
		}
	}

	userClaims := jwt.NewUserClaims(user.ID)
	userClaims.Permissions = userPerms
	userClaims.Expires = time.Now().Add(15 * time.Minute).Unix()

	userJWT, err := userClaims.Encode(h.conf.AccountKey)
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot encode user JWT: %v", err)
		return protodaemon.IssueJWTResponse{
			Error: err,
		}
	}

	return protodaemon.IssueJWTResponse{
		JWT: userJWT,
	}
}

func (h *Handler) CreateAgent(ctx context.Context, params map[string]string, req protodaemon.CreateAgentRequest) protodaemon.CreateAgentResponse {
	err := ValidateCreateAgentRequest(req)
	if err != nil {
		return protodaemon.CreateAgentResponse{
			Error: err,
		}
	}

	agentName := req.Name
	agentDesc := req.Description
	gatewayRef := req.GatewayRef

	gateway, err := h.conf.GatewayDirectory.Get(ctx, gatewayRef)
	if err != nil {
		if errors.Is(err, directory.ErrKeyNotFound) {
			err = fmt.Errorf("%q not found", gatewayRef)
		}
		h.logger.ErrorContext(ctx, "Cannot get gateway: %v", err)
		return protodaemon.CreateAgentResponse{
			Error: err,
		}
	}

	extra := make(map[string]string, len(gateway.Extra)+len(req.Extra))
	maps.Copy(extra, gateway.Extra)
	maps.Copy(extra, req.Extra)

	user, err := auth.GenerateUser(agentName)
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot generate a user: %v", err)
		return protodaemon.CreateAgentResponse{
			Error: err,
		}
	}

	agentJWT, err := user.Claims().Encode(h.conf.AccountKey)
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot encode user JWT: %v", err)
		return protodaemon.CreateAgentResponse{
			Error: err,
		}
	}

	agentSeed, err := user.KeyPair().Seed()
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot encode user seed: %v", err)
		return protodaemon.CreateAgentResponse{
			Error: err,
		}
	}

	agentID, err := user.KeyPair().PublicKey()
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot create agent ID: %v", err)
		return protodaemon.CreateAgentResponse{
			Error: err,
		}
	}

	agent, err := h.conf.AgentDirectory.Create(ctx, directory.AgentDirectoryEntry{
		ID:          agentID,
		Name:        agentName,
		Description: agentDesc,
		GatewayID:   gateway.ID,
		Config: directory.AgentBuildConfig{
			OS:      req.OS,
			Arch:    req.Arch,
			UserJWT: agentJWT,
			UserKey: string(agentSeed),
			Extra:   extra,
		},
		Commands:  copyProtoCommands(req.Commands),
		CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		if errors.Is(err, directory.ErrKeyExists) {
			err = fmt.Errorf("%q already exists", agentName)
		}
		h.logger.ErrorContext(ctx, "Cannot create agent: %v", err)
		return protodaemon.CreateAgentResponse{
			Error: err,
		}
	}
	defer func() {
		if err == nil {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err = h.conf.AgentDirectory.Delete(cleanupCtx, agent)
		if err != nil {
			h.logger.ErrorContext(ctx, "Cannot delete agent: %v", err)
		}
		cancel()
	}()

	resp, err := h.conf.Gateway.RegisterAgent(ctx, gateway.ID, protogw.RegisterAgentRequest{
		AgentID: agent.ID,
		OS:      agent.Config.OS,
		Arch:    agent.Config.Arch,
		Env:     agent.Config.Extra,
	})
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot register agent: %v", err)
		return protodaemon.CreateAgentResponse{
			Error: err,
		}
	}

	// Merge all properties together.
	if agent.Config.Extra == nil {
		agent.Config.Extra = make(map[string]string)
	}
	maps.Copy(agent.Config.Extra, resp.Env)

	_, err = h.conf.AgentDirectory.Update(ctx, agent)
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot create agent: %v", err)
		return protodaemon.CreateAgentResponse{
			Error: err,
		}
	}

	return protodaemon.CreateAgentResponse{}
}

func (h *Handler) GetAgent(ctx context.Context, params map[string]string, req protodaemon.GetAgentRequest) protodaemon.GetAgentResponse {
	err := ValidateGetAgentRequest(req)
	if err != nil {
		return protodaemon.GetAgentResponse{
			Error: err,
		}
	}

	agentRef := req.AgentRef

	agent, err := h.conf.AgentDirectory.Get(ctx, agentRef)
	if err != nil {
		if errors.Is(err, directory.ErrKeyNotFound) {
			err = fmt.Errorf("%q not found", agentRef)
		}
		return protodaemon.GetAgentResponse{
			Error: err,
		}
	}

	var gatewayName string
	gateway, err := h.conf.GatewayDirectory.Get(ctx, agent.GatewayID)
	if err != nil {
		if !errors.Is(err, directory.ErrKeyNotFound) {
			h.logger.ErrorContext(ctx, "Cannot get gateway: %v", err)
		}
	} else {
		gatewayName = gateway.Name
	}

	return protodaemon.GetAgentResponse{
		Agent: protodaemon.Agent{
			ID:          agent.ID,
			Name:        agent.Name,
			Description: agent.Description,
			GatewayID:   agent.GatewayID,
			GatewayName: gatewayName,
			OS:          agent.Config.OS,
			Arch:        agent.Config.Arch,
			JWT:         agent.Config.UserJWT,
			Key:         agent.Config.UserKey,
			Extra:       agent.Config.Extra,
			Commands:    copyDirectoryCommands(agent.Commands),
			CreatedAt:   agent.CreatedAt.Unix(),
		},
	}
}

func (h *Handler) ListAgents(ctx context.Context, params map[string]string, req protodaemon.ListAgentsRequest) protodaemon.ListAgentsResponse {
	entries, err := h.conf.AgentDirectory.List(ctx)
	if err != nil {
		return protodaemon.ListAgentsResponse{
			Error: err,
		}
	}

	gateways, err := h.conf.GatewayDirectory.List(ctx)
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot list gateways: %v", err)
	}

	names := make(map[string]string, len(gateways))
	for _, gateway := range gateways {
		names[gateway.ID] = gateway.Name
	}

	agents := make([]protodaemon.Agent, len(entries))
	for i, entry := range entries {
		agents[i] = protodaemon.Agent{
			ID:          entry.ID,
			Name:        entry.Name,
			Description: entry.Description,
			GatewayID:   entry.GatewayID,
			GatewayName: names[entry.GatewayID],
			OS:          entry.Config.OS,
			Arch:        entry.Config.Arch,
			CreatedAt:   entry.CreatedAt.Unix(),
		}
	}

	return protodaemon.ListAgentsResponse{
		Agents: agents,
	}
}

func (h *Handler) DeleteAgent(ctx context.Context, params map[string]string, req protodaemon.DeleteAgentRequest) protodaemon.DeleteAgentResponse {
	err := ValidateDeleteAgentRequest(req)
	if err != nil {
		return protodaemon.DeleteAgentResponse{
			Error: err,
		}
	}

	agent, err := h.conf.AgentDirectory.Get(ctx, req.AgentRef)
	if err != nil {
		if errors.Is(err, directory.ErrKeyNotFound) {
			err = fmt.Errorf("%q not found", req.AgentRef)
		}
		return protodaemon.DeleteAgentResponse{
			Error: err,
		}
	}

	_, err = h.conf.Gateway.UnregisterAgent(ctx, agent.GatewayID, protogw.UnregisterAgentRequest{
		AgentID: agent.ID,
	})
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot unregister agent: %v", err)
		return protodaemon.DeleteAgentResponse{
			Error: err,
		}
	}

	err = h.conf.AgentDirectory.Delete(ctx, agent)
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot delete agent: %v", err)
		return protodaemon.DeleteAgentResponse{
			Error: err,
		}
	}

	return protodaemon.DeleteAgentResponse{}
}

func (h *Handler) GetCommand(ctx context.Context, params map[string]string, req protodaemon.GetCommandRequest) protodaemon.GetCommandResponse {
	err := ValidateGetCommandRequest(req)
	if err != nil {
		return protodaemon.GetCommandResponse{
			Error: err,
		}
	}

	agent, err := h.conf.AgentDirectory.Get(ctx, req.AgentRef)
	if err != nil {
		if errors.Is(err, directory.ErrKeyNotFound) {
			err = fmt.Errorf("%q not found", req.AgentRef)
		}
		return protodaemon.GetCommandResponse{
			Error: err,
		}
	}

	command, ok := agent.Commands[req.Name]
	if !ok {
		return protodaemon.GetCommandResponse{
			Error: fmt.Errorf("%q not found", req.Name),
		}
	}

	copied := copyDirectoryCommands(map[string]directory.AgentCommand{
		req.Name: command,
	})

	return protodaemon.GetCommandResponse{
		Command: copied[req.Name],
	}
}

func (h *Handler) ListCommands(ctx context.Context, params map[string]string, req protodaemon.ListCommandsRequest) protodaemon.ListCommandsResponse {
	err := ValidateListCommandsRequest(req)
	if err != nil {
		return protodaemon.ListCommandsResponse{
			Error: err,
		}
	}

	agent, err := h.conf.AgentDirectory.Get(ctx, req.AgentRef)
	if err != nil {
		if errors.Is(err, directory.ErrKeyNotFound) {
			err = fmt.Errorf("%q not found", req.AgentRef)
		}
		return protodaemon.ListCommandsResponse{
			Error: err,
		}
	}

	return protodaemon.ListCommandsResponse{
		Commands: copyDirectoryCommands(agent.Commands),
	}
}

func (h *Handler) CreateGateway(ctx context.Context, params map[string]string, req protodaemon.CreateGatewayRequest) protodaemon.CreateGatewayResponse {
	err := ValidateCreateGatewayRequest(req)
	if err != nil {
		return protodaemon.CreateGatewayResponse{
			Error: err,
		}
	}

	gatewayID := req.PublicKey
	gatewayName := req.Name
	gatewayDesc := req.Description
	gatewayExtra := req.Extra

	claims := jwt.NewUserClaims(gatewayID)
	claims.Name = gatewayName
	claims.Permissions = newGatewayPermissions(gatewayID)

	gatewayJWT, err := claims.Encode(h.conf.AccountKey)
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot encode user JWT: %v", err)
		return protodaemon.CreateGatewayResponse{
			Error: err,
		}
	}

	gateway, err := h.conf.GatewayDirectory.Create(ctx, directory.GatewayDirectoryEntry{
		ID:          gatewayID,
		Name:        gatewayName,
		Description: gatewayDesc,
		JWT:         gatewayJWT,
		Extra:       gatewayExtra,
	})
	if err != nil {
		if errors.Is(err, directory.ErrKeyExists) {
			err = fmt.Errorf("%q already exists", gatewayName)
		}
		h.logger.ErrorContext(ctx, "Cannot create gateway: %v", err)
		return protodaemon.CreateGatewayResponse{
			Error: err,
		}
	}
	defer func() {
		if err == nil {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err = h.conf.GatewayDirectory.Delete(cleanupCtx, gateway)
		if err != nil {
			h.logger.ErrorContext(ctx, "Cannot delete gateway: %v", err)
		}
		cancel()
	}()

	return protodaemon.CreateGatewayResponse{
		ID: gateway.ID,
	}
}

func (h *Handler) GetGateway(ctx context.Context, params map[string]string, req protodaemon.GetGatewayRequest) protodaemon.GetGatewayResponse {
	err := ValidateGetGatewayRequest(req)
	if err != nil {
		return protodaemon.GetGatewayResponse{
			Error: err,
		}
	}

	gatewayRef := req.GatewayRef

	gateway, err := h.conf.GatewayDirectory.Get(ctx, gatewayRef)
	if err != nil {
		if errors.Is(err, directory.ErrKeyNotFound) {
			err = fmt.Errorf("%q not found", gatewayRef)
		}
		return protodaemon.GetGatewayResponse{
			Error: err,
		}
	}

	return protodaemon.GetGatewayResponse{
		Gateway: protodaemon.Gateway{
			ID:          gateway.ID,
			Name:        gateway.Name,
			Description: gateway.Description,
			JWT:         gateway.JWT,
			Extra:       gateway.Extra,
		},
	}
}

func (h *Handler) ListGateways(ctx context.Context, params map[string]string, req protodaemon.ListGatewaysRequest) protodaemon.ListGatewaysResponse {
	entries, err := h.conf.GatewayDirectory.List(ctx)
	if err != nil {
		return protodaemon.ListGatewaysResponse{
			Error: err,
		}
	}

	gateways := make([]protodaemon.Gateway, len(entries))
	for i := range entries {
		gateways[i] = protodaemon.Gateway{
			ID:          entries[i].ID,
			Name:        entries[i].Name,
			Description: entries[i].Description,
		}
	}

	return protodaemon.ListGatewaysResponse{
		Gateways: gateways,
	}
}

func (h *Handler) DeleteGateway(ctx context.Context, params map[string]string, req protodaemon.DeleteGatewayRequest) protodaemon.DeleteGatewayResponse {
	err := ValidateDeleteGatewayRequest(req)
	if err != nil {
		return protodaemon.DeleteGatewayResponse{
			Error: err,
		}
	}

	gateway, err := h.conf.GatewayDirectory.Get(ctx, req.GatewayRef)
	if err != nil {
		if errors.Is(err, directory.ErrKeyNotFound) {
			err = fmt.Errorf("%q not found", req.GatewayRef)
		}
		return protodaemon.DeleteGatewayResponse{
			Error: err,
		}
	}

	err = h.conf.GatewayDirectory.Delete(ctx, gateway)
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot delete gateway: %v", err)
		return protodaemon.DeleteGatewayResponse{
			Error: err,
		}
	}

	return protodaemon.DeleteGatewayResponse{}
}

func (h *Handler) CreateAdapter(ctx context.Context, params map[string]string, req protodaemon.CreateAdapterRequest) protodaemon.CreateAdapterResponse {
	err := ValidateCreateAdapterRequest(req)
	if err != nil {
		return protodaemon.CreateAdapterResponse{
			Error: err,
		}
	}

	name := req.Name
	description := req.Description
	gatewayRef := req.GatewayRef

	gateway, err := h.conf.GatewayDirectory.Get(ctx, gatewayRef)
	if err != nil {
		if errors.Is(err, directory.ErrKeyNotFound) {
			err = fmt.Errorf("%q not found", gatewayRef)
		}
		h.logger.ErrorContext(ctx, "Cannot get gateway: %v", err)
		return protodaemon.CreateAdapterResponse{
			Error: err,
		}
	}

	adapter, err := h.conf.AdapterDirectory.Create(ctx, directory.AdapterDirectoryEntry{
		ID:          nuid.Next(),
		Name:        name,
		Description: description,
		GatewayID:   gateway.ID,
		Config:      req.Config,
		CreatedAt:   time.Now().UTC(),
	})
	if err != nil {
		if errors.Is(err, directory.ErrKeyExists) {
			err = fmt.Errorf("%q already exists", name)
		}
		h.logger.ErrorContext(ctx, "Cannot create adapter: %v", err)
		return protodaemon.CreateAdapterResponse{
			Error: err,
		}
	}
	defer func() {
		if err == nil {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err = h.conf.AdapterDirectory.Delete(cleanupCtx, adapter)
		if err != nil {
			h.logger.ErrorContext(ctx, "Cannot delete adapter: %v", err)
		}
		cancel()
	}()

	resp, err := h.conf.Gateway.RegisterAdapter(ctx, gateway.ID, protogw.RegisterAdapterRequest{
		AdapterID: adapter.ID,
		Config:    adapter.Config,
	})
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot register adapter: %v", err)
		return protodaemon.CreateAdapterResponse{
			Error: err,
		}
	}

	if adapter.Config == nil {
		adapter.Config = make(map[string]any)
	}
	maps.Copy(adapter.Config, resp.Config)

	_, err = h.conf.AdapterDirectory.Update(ctx, adapter)
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot create adapter: %v", err)
		return protodaemon.CreateAdapterResponse{
			Error: err,
		}
	}

	return protodaemon.CreateAdapterResponse{
		ID: adapter.ID,
	}
}

func (h *Handler) GetAdapter(ctx context.Context, params map[string]string, req protodaemon.GetAdapterRequest) protodaemon.GetAdapterResponse {
	err := ValidateGetAdapterRequest(req)
	if err != nil {
		return protodaemon.GetAdapterResponse{
			Error: err,
		}
	}

	adapterRef := req.AdapterRef

	adapter, err := h.conf.AdapterDirectory.Get(ctx, adapterRef)
	if err != nil {
		if errors.Is(err, directory.ErrKeyNotFound) {
			err = fmt.Errorf("%q not found", adapterRef)
		}
		return protodaemon.GetAdapterResponse{
			Error: err,
		}
	}

	var gatewayName string
	gateway, err := h.conf.GatewayDirectory.Get(ctx, adapter.GatewayID)
	if err != nil {
		if !errors.Is(err, directory.ErrKeyNotFound) {
			h.logger.ErrorContext(ctx, "Cannot get gateway: %v", err)
		}
	} else {
		gatewayName = gateway.Name
	}

	return protodaemon.GetAdapterResponse{
		Adapter: protodaemon.Adapter{
			ID:          adapter.ID,
			Name:        adapter.Name,
			Description: adapter.Description,
			GatewayID:   adapter.GatewayID,
			GatewayName: gatewayName,
			Config:      adapter.Config,
			CreatedAt:   adapter.CreatedAt.Unix(),
		},
	}
}

func (h *Handler) ListAdapters(ctx context.Context, params map[string]string, req protodaemon.ListAdaptersRequest) protodaemon.ListAdaptersResponse {
	entries, err := h.conf.AdapterDirectory.List(ctx)
	if err != nil {
		return protodaemon.ListAdaptersResponse{
			Error: err,
		}
	}

	gateways, err := h.conf.GatewayDirectory.List(ctx)
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot list gateways: %v", err)
	}

	names := make(map[string]string, len(gateways))
	for _, gateway := range gateways {
		names[gateway.ID] = gateway.Name
	}

	adapters := make([]protodaemon.Adapter, len(entries))
	for i, entry := range entries {
		adapters[i] = protodaemon.Adapter{
			ID:          entry.ID,
			Name:        entry.Name,
			Description: entry.Description,
			GatewayID:   entry.GatewayID,
			GatewayName: names[entry.GatewayID],
			Config:      entry.Config,
			CreatedAt:   entry.CreatedAt.Unix(),
		}
	}

	return protodaemon.ListAdaptersResponse{
		Adapters: adapters,
	}
}

func (h *Handler) DeleteAdapter(ctx context.Context, params map[string]string, req protodaemon.DeleteAdapterRequest) protodaemon.DeleteAdapterResponse {
	err := ValidateDeleteAdapterRequest(req)
	if err != nil {
		return protodaemon.DeleteAdapterResponse{
			Error: err,
		}
	}

	adapter, err := h.conf.AdapterDirectory.Get(ctx, req.AdapterRef)
	if err != nil {
		if errors.Is(err, directory.ErrKeyNotFound) {
			err = fmt.Errorf("%q not found", req.AdapterRef)
		}
		return protodaemon.DeleteAdapterResponse{
			Error: err,
		}
	}

	_, err = h.conf.Gateway.UnregisterAdapter(ctx, adapter.GatewayID, protogw.UnregisterAdapterRequest{
		AdapterID: adapter.ID,
	})
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot unregister adapter: %v", err)
		return protodaemon.DeleteAdapterResponse{
			Error: err,
		}
	}

	err = h.conf.AdapterDirectory.Delete(ctx, adapter)
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot delete adapter: %v", err)
		return protodaemon.DeleteAdapterResponse{
			Error: err,
		}
	}

	return protodaemon.DeleteAdapterResponse{}
}

func (h *Handler) CreateJob(ctx context.Context, params map[string]string, req protodaemon.CreateJobRequest) protodaemon.CreateJobResponse {
	err := ValidateCreateJobRequest(req)
	if err != nil {
		return protodaemon.CreateJobResponse{
			Error: err,
		}
	}

	agentRef := req.AgentRef
	cmd := req.Command
	cmdArgs := req.Args
	cmdEnv := req.Env

	agent, err := h.conf.AgentDirectory.Get(ctx, agentRef)
	if err != nil {
		if errors.Is(err, directory.ErrKeyNotFound) {
			err = fmt.Errorf("%q not found", agentRef)
		}
		h.logger.ErrorContext(ctx, "Cannot get agent: %v", err)
		return protodaemon.CreateJobResponse{
			Error: err,
		}
	}

	job, err := h.conf.JobDirectory.Create(ctx, directory.JobDirectoryEntry{
		ID:        nuid.Next(),
		AgentID:   agent.ID,
		WorkerID:  "", // Intentionally empty.
		GatewayID: agent.GatewayID,
		Config: directory.JobConfig{
			Command: req.Command,
			Args:    req.Args,
			Env:     req.Env,
		},
		CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		if errors.Is(err, directory.ErrKeyExists) {
			err = fmt.Errorf("%q already exists", job.ID)
		}
		h.logger.ErrorContext(ctx, "Cannot create job: %v", err)
		return protodaemon.CreateJobResponse{
			Error: err,
		}
	}
	defer func() {
		if err == nil {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err = h.conf.JobDirectory.Delete(cleanupCtx, job)
		if err != nil {
			h.logger.ErrorContext(ctx, "Cannot delete job: %v", err)
		}
		cancel()
	}()

	resp, err := h.conf.Gateway.CreateJob(ctx, agent.GatewayID, protogw.CreateJobRequest{
		AgentID: agent.ID,
		Command: cmd,
		Args:    cmdArgs,
		Env:     cmdEnv,
	})
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot create job: %v", err)
		return protodaemon.CreateJobResponse{
			Error: err,
		}
	}

	job.WorkerID = resp.JobID
	_, err = h.conf.JobDirectory.Update(ctx, job)
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot update job: %v", err)
		return protodaemon.CreateJobResponse{
			Error: err,
		}
	}

	return protodaemon.CreateJobResponse{
		JobID: job.ID,
	}
}

func (h *Handler) GetJob(ctx context.Context, params map[string]string, req protodaemon.GetJobRequest) protodaemon.GetJobResponse {
	err := ValidateGetJobRequest(req)
	if err != nil {
		return protodaemon.GetJobResponse{
			Error: err,
		}
	}

	job, err := h.conf.JobDirectory.Get(ctx, req.JobRef)
	if err != nil {
		if errors.Is(err, directory.ErrKeyNotFound) {
			err = fmt.Errorf("%q not found", req.JobRef)
		}
		return protodaemon.GetJobResponse{
			Error: err,
		}
	}

	var gatewayName string
	gateway, err := h.conf.GatewayDirectory.Get(ctx, job.GatewayID)
	if err != nil {
		if !errors.Is(err, directory.ErrKeyNotFound) {
			h.logger.ErrorContext(ctx, "Cannot get gateway: %v", err)
		}
	} else {
		gatewayName = gateway.Name
	}

	var agentName string
	agent, err := h.conf.AgentDirectory.Get(ctx, job.AgentID)
	if err != nil {
		if !errors.Is(err, directory.ErrKeyNotFound) {
			h.logger.ErrorContext(ctx, "Cannot get agent: %v", err)
		}
	} else {
		agentName = agent.Name
	}

	return protodaemon.GetJobResponse{
		Job: protodaemon.Job{
			ID:          job.ID,
			GatewayID:   job.GatewayID,
			GatewayName: gatewayName,
			AgentID:     job.AgentID,
			AgentName:   agentName,
			WorkerID:    job.WorkerID,
			Command:     job.Config.Command,
			Args:        job.Config.Args,
			Env:         job.Config.Env,
			Status: protodaemon.JobStatus{
				Status:    job.State.Status,
				Error:     job.State.Error,
				UpdatedAt: job.State.UpdatedAt.Unix(),
			},
			CreatedAt: job.CreatedAt.Unix(),
		},
	}
}

func (h *Handler) ListJobs(ctx context.Context, params map[string]string, req protodaemon.ListJobsRequest) protodaemon.ListJobsResponse {
	err := ValidateListJobsRequest(req)
	if err != nil {
		return protodaemon.ListJobsResponse{
			Error: err,
		}
	}

	var entries []directory.JobDirectoryEntry
	if req.AgentRef == "" {
		entries, err = h.conf.JobDirectory.List(ctx)
	} else {
		entries, err = h.conf.JobDirectory.ListByAgentID(ctx, req.AgentRef)
	}
	if err != nil {
		return protodaemon.ListJobsResponse{
			Error: err,
		}
	}

	agents, err := h.conf.AgentDirectory.List(ctx)
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot list agents: %v", err)
	}
	agentNames := make(map[string]string, len(agents))
	for _, agent := range agents {
		agentNames[agent.ID] = agent.Name
	}

	jobs := make([]protodaemon.Job, len(entries))
	for i := range entries {
		jobs[i] = protodaemon.Job{
			ID:        entries[i].ID,
			AgentID:   entries[i].AgentID,
			AgentName: agentNames[entries[i].AgentID],
			Command:   entries[i].Config.Command,
			Args:      entries[i].Config.Args,
			Status: protodaemon.JobStatus{
				Status:    entries[i].State.Status,
				UpdatedAt: entries[i].State.UpdatedAt.Unix(),
			},
		}
	}

	return protodaemon.ListJobsResponse{
		Jobs: jobs,
	}
}

func (h *Handler) DeleteJob(ctx context.Context, params map[string]string, req protodaemon.DeleteJobRequest) protodaemon.DeleteJobResponse {
	err := ValidateDeleteJobRequest(req)
	if err != nil {
		return protodaemon.DeleteJobResponse{
			Error: err,
		}
	}

	job, err := h.conf.JobDirectory.Get(ctx, req.JobRef)
	if err != nil {
		if errors.Is(err, directory.ErrKeyNotFound) {
			err = fmt.Errorf("%q not found", req.JobRef)
		}
		return protodaemon.DeleteJobResponse{
			Error: err,
		}
	}

	err = h.conf.JobDirectory.Delete(ctx, job)
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot delete job: %v", err)
		return protodaemon.DeleteJobResponse{
			Error: err,
		}
	}

	return protodaemon.DeleteJobResponse{}
}

func (h *Handler) CancelJob(ctx context.Context, params map[string]string, req protodaemon.CancelJobRequest) protodaemon.CancelJobResponse {
	err := ValidateCancelJobRequest(req)
	if err != nil {
		return protodaemon.CancelJobResponse{
			Error: err,
		}
	}

	job, err := h.conf.JobDirectory.Get(ctx, req.JobRef)
	if err != nil {
		if errors.Is(err, directory.ErrKeyNotFound) {
			err = fmt.Errorf("%q not found", req.JobRef)
		}
		return protodaemon.CancelJobResponse{
			Error: err,
		}
	}

	_, err = h.conf.Gateway.CancelJob(ctx, job.GatewayID, protogw.CancelJobRequest{
		AgentID: job.AgentID,
		JobID:   job.ID,
	})
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot cancel job: %v", err)
		return protodaemon.CancelJobResponse{
			Error: err,
		}
	}

	return protodaemon.CancelJobResponse{}
}

func (h *Handler) GetJobOutput(ctx context.Context, params map[string]string, req protodaemon.GetJobOutputRequest) protodaemon.GetJobOutputResponse {
	err := ValidateGetJobOutputRequest(req)
	if err != nil {
		return protodaemon.GetJobOutputResponse{
			Error: err,
		}
	}

	job, err := h.conf.JobDirectory.Get(ctx, req.JobRef)
	if err != nil {
		if errors.Is(err, directory.ErrKeyNotFound) {
			err = fmt.Errorf("%q not found", req.JobRef)
		}
		return protodaemon.GetJobOutputResponse{
			Error: err,
		}
	}

	resp, err := h.conf.Gateway.ReadJobOutput(ctx, job.GatewayID, protogw.JobOutputRequest{
		AgentID: job.AgentID,
		JobID:   job.ID,
		Offset:  req.Offset,
	})
	if err != nil {
		h.logger.ErrorContext(ctx, "Cannot get job output: %v", err)
		return protodaemon.GetJobOutputResponse{
			Error: err,
		}
	}

	return protodaemon.GetJobOutputResponse{
		Data: resp.Data,
	}
}

func (h *Handler) CheckHealth(ctx context.Context, params map[string]string, req protodaemon.HealthCheckRequest) protodaemon.HealthCheckResponse {
	return protodaemon.HealthCheckResponse{
		Status: "ok",
	}
}

type Message struct {
	msg     message.Msg
	subject string
	data    any
}

func (m Message) ID() string {
	return m.msg.ID()
}

func (m Message) Subject() string {
	return m.subject
}

func (m Message) ReplySubject() string {
	return ""
}

func (m Message) Data() any {
	return m.data
}

func (m Message) Ack() error {
	return m.msg.Ack()
}

type (
	adapterFn         func(context.Context, map[string]string, any) any
	fn[Req, Resp any] func(context.Context, map[string]string, Req) Resp
)

func adapter[Req, Resp any](fn fn[Req, Resp]) adapterFn {
	return func(ctx context.Context, params map[string]string, req any) any {
		return fn(ctx, params, req.(Req))
	}
}

func match(route, subject string) (map[string]string, bool) {
	// Split route and subject into segments
	routeParts := strings.Split(route, ".")
	subjectParts := strings.Split(subject, ".")

	// Check if lengths match
	if len(routeParts) != len(subjectParts) {
		return nil, false
	}

	// Initialize result map for variables
	params := make(map[string]string)

	// Compare each segment
	for i, routePart := range routeParts {
		// Check if routePart is a variable (starts with < and ends with >)
		if strings.HasPrefix(routePart, "<") && strings.HasSuffix(routePart, ">") {
			// Extract variable name (remove < and >)
			varName := strings.TrimPrefix(strings.TrimSuffix(routePart, ">"), "<")
			// Validate variable name doesn't contain < or >
			if strings.Contains(varName, "<") || strings.Contains(varName, ">") {
				return nil, false
			}
			// Store variable name and corresponding subject value
			params[varName] = subjectParts[i]
		} else {
			// If not a variable, segments must match exactly
			if routePart != subjectParts[i] {
				return nil, false
			}
		}
	}

	return params, true
}

func copyProtoCommands(in map[string]protodaemon.AgentCommand) map[string]directory.AgentCommand {
	out := make(map[string]directory.AgentCommand, len(in))
	for name, command := range in {
		flags := make(map[string]directory.AgentCommandFlag, len(command.Flags))
		for flagName, flag := range command.Flags {
			flags[flagName] = directory.AgentCommandFlag{
				Description: flag.Description,
				Default:     flag.Default,
				Required:    flag.Required,
			}
		}

		env := make(map[string]directory.AgentCommandVar, len(command.Environment))
		for envName, variable := range command.Environment {
			env[envName] = directory.AgentCommandVar{
				Value:       variable.Value,
				Description: variable.Description,
			}
		}

		out[name] = directory.AgentCommand{
			Description: command.Description,
			Flags:       flags,
			Environment: env,
		}
	}
	return out
}

func copyDirectoryCommands(in map[string]directory.AgentCommand) map[string]protodaemon.AgentCommand {
	out := make(map[string]protodaemon.AgentCommand, len(in))
	for name, command := range in {
		flags := make(map[string]protodaemon.AgentCommandFlag, len(command.Flags))
		for flagName, flag := range command.Flags {
			flags[flagName] = protodaemon.AgentCommandFlag{
				Description: flag.Description,
				Default:     flag.Default,
				Required:    flag.Required,
			}
		}

		env := make(map[string]protodaemon.AgentCommandVar, len(command.Environment))
		for envName, variable := range command.Environment {
			env[envName] = protodaemon.AgentCommandVar{
				Value:       variable.Value,
				Description: variable.Description,
			}
		}

		out[name] = protodaemon.AgentCommand{
			Description: command.Description,
			Flags:       flags,
			Environment: env,
		}
	}
	return out
}

func newClientPermissions(clientID string, pubPerms []string) (jwt.Permissions, error) {
	return jwt.Permissions{
		Pub: jwt.Permission{
			Allow: append([]string{
				protoinbox.Prefix("*") + ".>",
			}, pubPerms...),
		},
		Sub: jwt.Permission{
			Allow: []string{
				protoinbox.Prefix(clientID) + ".>",
			},
		},
	}, nil
}

func newRefreshTokenPermissions(clientID string) (jwt.Permissions, error) {
	return jwt.Permissions{
		Pub: jwt.Permission{
			Allow: []string{
				protodaemon.IssueJWTSubject(clientID),
				protoinbox.Prefix("*") + ".>",
			},
		},
		Sub: jwt.Permission{
			Allow: []string{
				protoinbox.Prefix(clientID) + ".>",
			},
		},
	}, nil
}

func newGatewayPermissions(gatewayID string) jwt.Permissions {
	return jwt.Permissions{
		Pub: jwt.Permission{
			Allow: []string{
				/*"$JS.API.STREAM.INFO." + gatewayID,
				"$JS.API.STREAM.INFO.OBJ_" + gatewayID,
				"$JS.API.STREAM.PURGE.OBJ_" + gatewayID,*/
				fmt.Sprintf("$JS.API.CONSUMER.INFO.%s.%s", gatewayID, gatewayID),
				fmt.Sprintf("$JS.API.CONSUMER.MSG.NEXT.%s.%s", gatewayID, gatewayID),
				fmt.Sprintf("$JS.ACK.%s.%s.>", gatewayID, gatewayID),
				protoinbox.Prefix("*") + ".>",
				/*fmt.Sprintf("$JS.API.CONSUMER.CREATE.OBJ_%s.>", gatewayID),
				fmt.Sprintf("$JS.API.CONSUMER.DELETE.OBJ_%s.*", gatewayID),
				fmt.Sprintf("$JS.API.DIRECT.GET.OBJ_%s.>", gatewayID),*/
				/*fmt.Sprintf("$O.%s.M.*", gatewayID),
				fmt.Sprintf("$O.%s.C.*", gatewayID),*/
			},
		},
		Sub: jwt.Permission{
			Allow: []string{
				protoinbox.Prefix(gatewayID) + ".>",
				protogw.RegisterAgentSubject(gatewayID),
				protogw.UnregisterAgentSubject(gatewayID),
				protogw.RegisterAdapterSubject(gatewayID),
				protogw.UnregisterAdapterSubject(gatewayID),
				protogw.CreateJobSubject(gatewayID),
				protogw.CancelJobSubject(gatewayID),
				protogw.JobOutputSubject(gatewayID),
				protogw.JobInputSubject(gatewayID),
			},
		},
	}
}
