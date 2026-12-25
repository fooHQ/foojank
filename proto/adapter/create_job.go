package adapter

import (
	"errors"
	"io"

	"github.com/dtn7/cboring"
)

// CreateJob is a message stored on an agent's queue.
// Command, Args, and Env are the worker to start. An adapter reads it with
// GetMessages and delivers it to that agent.
type CreateJob struct {
	AgentID string
	JobID   string
	Command string
	Args    []string
	Env     []string
}

// MarshalCbor encodes the message as a CBOR array:
// [agentID, jobID, command, args, env].
func (m *CreateJob) MarshalCbor(w io.Writer) error {
	err := cboring.WriteArrayLength(5, w)
	if err != nil {
		return err
	}

	for _, s := range []string{m.AgentID, m.JobID, m.Command} {
		err := cboring.WriteTextString(s, w)
		if err != nil {
			return err
		}
	}

	err = writeStringSlice(m.Args, w)
	if err != nil {
		return err
	}

	return writeStringSlice(m.Env, w)
}

// UnmarshalCbor decodes the message from its CBOR representation.
func (m *CreateJob) UnmarshalCbor(r io.Reader) error {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return err
	}
	if l != 5 {
		return errors.New("invalid message array length")
	}

	for _, f := range []*string{&m.AgentID, &m.JobID, &m.Command} {
		s, err := cboring.ReadTextString(r)
		if err != nil {
			return err
		}
		*f = s
	}

	args, err := readStringSlice(r)
	if err != nil {
		return err
	}

	env, err := readStringSlice(r)
	if err != nil {
		return err
	}

	m.Args = args
	m.Env = env

	return nil
}
