package adapter

import (
	"errors"
	"io"

	"github.com/dtn7/cboring"
)

// CancelJob is a message stored on an agent's queue.
// An adapter reads it with GetMessages and delivers it to that agent.
type CancelJob struct {
	AgentID string
	JobID   string
}

// MarshalCbor encodes the message as a CBOR array: [agentID, jobID].
func (m *CancelJob) MarshalCbor(w io.Writer) error {
	err := cboring.WriteArrayLength(2, w)
	if err != nil {
		return err
	}

	err = cboring.WriteTextString(m.AgentID, w)
	if err != nil {
		return err
	}

	return cboring.WriteTextString(m.JobID, w)
}

// UnmarshalCbor decodes the message from its CBOR representation.
func (m *CancelJob) UnmarshalCbor(r io.Reader) error {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return err
	}
	if l != 2 {
		return errors.New("invalid message array length")
	}

	agentID, err := cboring.ReadTextString(r)
	if err != nil {
		return err
	}
	m.AgentID = agentID

	jobID, err := cboring.ReadTextString(r)
	if err != nil {
		return err
	}
	m.JobID = jobID

	return nil
}
