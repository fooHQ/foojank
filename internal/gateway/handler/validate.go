package handler

import (
	"errors"

	"github.com/foohq/foojank/internal/directory"
	protogw "github.com/foohq/foojank/proto/gateway"
)

func validateAgentID(id string) error {
	if id == "" {
		return errors.New("agent id is required")
	}
	return directory.ValidateKey(id)
}

func validateAdapterID(id string) error {
	if id == "" {
		return errors.New("adapter id is required")
	}
	return directory.ValidateKey(id)
}

func validateJobID(id string) error {
	if id == "" {
		return errors.New("job id is required")
	}
	return directory.ValidateKey(id)
}

func ValidateRegisterAdapterRequest(req protogw.RegisterAdapterRequest) error {
	return validateAdapterID(req.AdapterID)
}

func ValidateUnregisterAdapterRequest(req protogw.UnregisterAdapterRequest) error {
	return validateAdapterID(req.AdapterID)
}

func ValidateRegisterAgentRequest(req protogw.RegisterAgentRequest) error {
	err := validateAgentID(req.AgentID)
	if err != nil {
		return err
	}
	if req.OS == "" {
		return errors.New("os is required")
	}
	if req.Arch == "" {
		return errors.New("arch is required")
	}
	return nil
}

func ValidateUnregisterAgentRequest(req protogw.UnregisterAgentRequest) error {
	return validateAgentID(req.AgentID)
}

func ValidateCreateJobRequest(req protogw.CreateJobRequest) error {
	err := validateAgentID(req.AgentID)
	if err != nil {
		return err
	}
	if req.Command == "" {
		return errors.New("command is required")
	}
	return nil
}

func ValidateCancelJobRequest(req protogw.CancelJobRequest) error {
	err := validateAgentID(req.AgentID)
	if err != nil {
		return err
	}
	return validateJobID(req.JobID)
}

func ValidateJobInputRequest(req protogw.JobInputRequest) error {
	err := validateAgentID(req.AgentID)
	if err != nil {
		return err
	}
	return validateJobID(req.JobID)
}

func ValidateJobOutputRequest(req protogw.JobOutputRequest) error {
	err := validateAgentID(req.AgentID)
	if err != nil {
		return err
	}
	return validateJobID(req.JobID)
}
