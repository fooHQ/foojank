package handler

import (
	"context"
	"database/sql"
	"strings"
	"uuid"

	"github.com/foohq/foojank/internal/sqlkv"
	"github.com/foohq/foojank/internal/sqlqueue"
	protoadapter "github.com/foohq/foojank/proto/adapter"
	protogw "github.com/foohq/foojank/proto/gateway"

	"github.com/foohq/foojank/internal/log"
	"github.com/foohq/foojank/internal/message"
)

// Notifier is rung after an adapter row is committed. It carries no id.
// The caller reads the adapters table to see what changed.
type Notifier interface {
	Notify()
}

type Config struct {
	DB               *sql.DB
	AllRegistrations *sqlkv.Store
	Registrations    *sqlqueue.Queue
	Messages         *sqlqueue.Queue
	Adapters         *sqlkv.Store
	Changes          Notifier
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
		protogw.RegisterAgentSubject("<gateway>"):     adapter(h.RegisterAgent),
		protogw.UnregisterAgentSubject("<gateway>"):   adapter(h.UnregisterAgent),
		protogw.RegisterAdapterSubject("<gateway>"):   adapter(h.RegisterAdapter),
		protogw.UnregisterAdapterSubject("<gateway>"): adapter(h.UnregisterAdapter),
		protogw.CreateJobSubject("<gateway>"):         adapter(h.CreateJob),
		protogw.CancelJobSubject("<gateway>"):         adapter(h.CancelJob),
		protogw.JobInputSubject("<gateway>"):          adapter(h.WriteJobInput),
		protogw.JobOutputSubject("<gateway>"):         adapter(h.ReadJobOutput),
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

func (h *Handler) RegisterAdapter(ctx context.Context, params map[string]string, req protogw.RegisterAdapterRequest) protogw.RegisterAdapterResponse {
	err := ValidateRegisterAdapterRequest(req)
	if err != nil {
		return protogw.RegisterAdapterResponse{
			Error: err,
		}
	}

	tx, err := h.conf.DB.BeginTx(ctx, nil)
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot register adapter: %v", err)
		return protogw.RegisterAdapterResponse{
			Error: err,
		}
	}
	defer tx.Rollback()

	payload, err := protogw.Marshal(req)
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot register adapter: %v", err)
		return protogw.RegisterAdapterResponse{
			Error: err,
		}
	}

	err = h.conf.Adapters.Insert(ctx, tx, req.AdapterID, payload)
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot register adapter: %v", err)
		return protogw.RegisterAdapterResponse{
			Error: err,
		}
	}

	agents, err := h.conf.AllRegistrations.List(ctx, tx)
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot register adapter: %v", err)
		return protogw.RegisterAdapterResponse{
			Error: err,
		}
	}

	for _, agent := range agents {
		err = h.conf.Registrations.Push(ctx, tx, req.AdapterID, agent.Payload)
		if err != nil {
			h.logger.WarnContext(ctx, "Cannot register adapter: %v", err)
			return protogw.RegisterAdapterResponse{
				Error: err,
			}
		}
	}

	err = tx.Commit()
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot register adapter: %v", err)
		return protogw.RegisterAdapterResponse{
			Error: err,
		}
	}

	h.notify()
	return protogw.RegisterAdapterResponse{}
}

func (h *Handler) UnregisterAdapter(ctx context.Context, params map[string]string, req protogw.UnregisterAdapterRequest) protogw.UnregisterAdapterResponse {
	err := ValidateUnregisterAdapterRequest(req)
	if err != nil {
		return protogw.UnregisterAdapterResponse{
			Error: err,
		}
	}

	tx, err := h.conf.DB.BeginTx(ctx, nil)
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot unregister adapter: %v", err)
		return protogw.UnregisterAdapterResponse{
			Error: err,
		}
	}
	defer tx.Rollback()

	err = h.conf.Adapters.Delete(ctx, tx, req.AdapterID)
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot unregister adapter: %v", err)
		return protogw.UnregisterAdapterResponse{
			Error: err,
		}
	}

	err = h.conf.Registrations.Clear(ctx, tx, req.AdapterID)
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot unregister adapter: %v", err)
		return protogw.UnregisterAdapterResponse{
			Error: err,
		}
	}

	err = tx.Commit()
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot unregister adapter: %v", err)
		return protogw.UnregisterAdapterResponse{
			Error: err,
		}
	}

	h.notify()
	return protogw.UnregisterAdapterResponse{}
}

func (h *Handler) notify() {
	if h.conf.Changes == nil {
		return
	}
	h.conf.Changes.Notify()
}

func (h *Handler) RegisterAgent(ctx context.Context, params map[string]string, req protogw.RegisterAgentRequest) protogw.RegisterAgentResponse {
	err := ValidateRegisterAgentRequest(req)
	if err != nil {
		return protogw.RegisterAgentResponse{
			Error: err,
		}
	}

	b, err := protoadapter.Marshal(protoadapter.RegisterAgent{
		AgentID: req.AgentID,
		OS:      req.OS,
		Arch:    req.Arch,
		Env:     req.Env,
	})
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot register agent: %v", err)
		return protogw.RegisterAgentResponse{
			Error: err,
		}
	}

	tx, err := h.conf.DB.BeginTx(ctx, nil)
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot register agent: %v", err)
		return protogw.RegisterAgentResponse{
			Error: err,
		}
	}
	defer tx.Rollback()

	err = h.conf.AllRegistrations.Insert(ctx, tx, req.AgentID, b)
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot register agent: %v", err)
		return protogw.RegisterAgentResponse{
			Error: err,
		}
	}

	adapters, err := h.conf.Adapters.List(ctx, tx)
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot register agent: %v", err)
		return protogw.RegisterAgentResponse{
			Error: err,
		}
	}

	for _, adapter := range adapters {
		err = h.conf.Registrations.Push(ctx, tx, adapter.ID, b)
		if err != nil {
			h.logger.WarnContext(ctx, "Cannot register agent: %v", err)
			return protogw.RegisterAgentResponse{
				Error: err,
			}
		}
	}

	err = tx.Commit()
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot register agent: %v", err)
		return protogw.RegisterAgentResponse{
			Error: err,
		}
	}

	return protogw.RegisterAgentResponse{}
}

func (h *Handler) UnregisterAgent(ctx context.Context, params map[string]string, req protogw.UnregisterAgentRequest) protogw.UnregisterAgentResponse {
	err := ValidateUnregisterAgentRequest(req)
	if err != nil {
		return protogw.UnregisterAgentResponse{
			Error: err,
		}
	}

	b, err := protoadapter.Marshal(protoadapter.UnregisterAgent{
		AgentID: req.AgentID,
	})
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot unregister agent: %v", err)
		return protogw.UnregisterAgentResponse{
			Error: err,
		}
	}

	tx, err := h.conf.DB.BeginTx(ctx, nil)
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot unregister agent: %v", err)
		return protogw.UnregisterAgentResponse{
			Error: err,
		}
	}
	defer tx.Rollback()

	_, err = h.conf.AllRegistrations.Get(ctx, tx, req.AgentID)
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot unregister agent: %v", err)
		return protogw.UnregisterAgentResponse{
			Error: err,
		}
	}

	adapters, err := h.conf.Adapters.List(ctx, tx)
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot unregister agent: %v", err)
		return protogw.UnregisterAgentResponse{
			Error: err,
		}
	}
	for _, adapter := range adapters {
		err := h.conf.Registrations.Push(ctx, tx, adapter.ID, b)
		if err != nil {
			h.logger.WarnContext(ctx, "Cannot unregister agent: %v", err)
			return protogw.UnregisterAgentResponse{
				Error: err,
			}
		}
	}

	err = h.conf.AllRegistrations.Delete(ctx, tx, req.AgentID)
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot unregister agent: %v", err)
		return protogw.UnregisterAgentResponse{
			Error: err,
		}
	}

	err = tx.Commit()
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot unregister agent: %v", err)
		return protogw.UnregisterAgentResponse{
			Error: err,
		}
	}
	return protogw.UnregisterAgentResponse{}
}

func (h *Handler) CreateJob(ctx context.Context, params map[string]string, req protogw.CreateJobRequest) protogw.CreateJobResponse {
	err := ValidateCreateJobRequest(req)
	if err != nil {
		return protogw.CreateJobResponse{
			Error: err,
		}
	}

	jobID := uuid.New().String()

	b, err := protoadapter.Marshal(protoadapter.CreateJob{
		AgentID: req.AgentID,
		JobID:   jobID,
		Command: req.Command,
		Args:    req.Args,
		Env:     req.Env,
	})
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot create job: %v", err)
		return protogw.CreateJobResponse{
			Error: err,
		}
	}

	err = h.conf.Messages.Push(ctx, h.conf.DB, req.AgentID, b)
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot create job: %v", err)
		return protogw.CreateJobResponse{
			Error: err,
		}
	}

	return protogw.CreateJobResponse{
		JobID: jobID,
	}
}

func (h *Handler) CancelJob(ctx context.Context, params map[string]string, req protogw.CancelJobRequest) protogw.CancelJobResponse {
	err := ValidateCancelJobRequest(req)
	if err != nil {
		return protogw.CancelJobResponse{
			Error: err,
		}
	}

	b, err := protoadapter.Marshal(protoadapter.CancelJob{
		AgentID: req.AgentID,
		JobID:   req.JobID,
	})
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot cancel job: %v", err)
		return protogw.CancelJobResponse{
			Error: err,
		}
	}

	err = h.conf.Messages.Push(ctx, h.conf.DB, req.AgentID, b)
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot cancel job: %v", err)
		return protogw.CancelJobResponse{
			Error: err,
		}
	}

	return protogw.CancelJobResponse{}
}

func (h *Handler) WriteJobInput(ctx context.Context, params map[string]string, req protogw.JobInputRequest) protogw.JobInputResponse {
	err := ValidateJobInputRequest(req)
	if err != nil {
		return protogw.JobInputResponse{
			Error: err,
		}
	}

	b, err := protoadapter.Marshal(protoadapter.JobInput{
		AgentID: req.AgentID,
		JobID:   req.JobID,
		Data:    req.Data,
	})
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot write job input: %v", err)
		return protogw.JobInputResponse{
			Error: err,
		}
	}

	err = h.conf.Messages.Push(ctx, h.conf.DB, req.AgentID, b)
	if err != nil {
		h.logger.WarnContext(ctx, "Cannot write job input: %v", err)
		return protogw.JobInputResponse{
			Error: err,
		}
	}

	return protogw.JobInputResponse{}
}

func (h *Handler) ReadJobOutput(ctx context.Context, params map[string]string, req protogw.JobOutputRequest) protogw.JobOutputResponse {
	err := ValidateJobOutputRequest(req)
	if err != nil {
		return protogw.JobOutputResponse{
			Error: err,
		}
	}

	return protogw.JobOutputResponse{}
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
