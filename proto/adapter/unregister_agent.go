package adapter

import (
	"errors"
	"io"

	"github.com/dtn7/cboring"
)

// UnregisterAgent is a registration notice stored when an agent unregisters.
// An adapter reads it with GetRegistrations.
type UnregisterAgent struct {
	AgentID string
}

// MarshalCbor encodes the notice as a CBOR array: [agentID].
func (m *UnregisterAgent) MarshalCbor(w io.Writer) error {
	err := cboring.WriteArrayLength(1, w)
	if err != nil {
		return err
	}

	return cboring.WriteTextString(m.AgentID, w)
}

// UnmarshalCbor decodes the notice from its CBOR representation.
func (m *UnregisterAgent) UnmarshalCbor(r io.Reader) error {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return err
	}
	if l != 1 {
		return errors.New("invalid message array length")
	}

	agentID, err := cboring.ReadTextString(r)
	if err != nil {
		return err
	}
	m.AgentID = agentID

	return nil
}
