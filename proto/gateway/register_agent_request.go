package gateway

import (
	"errors"
	"io"

	"github.com/dtn7/cboring"
)

// RegisterAgentRequest is a request to register an agent with the gateway.
// Extra holds the user-provided part of the environment the agent is compiled with.
type RegisterAgentRequest struct {
	AgentID string
	Extra   map[string]any
}

// MarshalCbor encodes the request as a CBOR array: [agentID, extra].
func (m *RegisterAgentRequest) MarshalCbor(w io.Writer) error {
	err := cboring.WriteArrayLength(2, w)
	if err != nil {
		return err
	}

	err = cboring.WriteTextString(m.AgentID, w)
	if err != nil {
		return err
	}

	return writeAnyMap(m.Extra, w)
}

// UnmarshalCbor decodes the request from its CBOR representation.
func (m *RegisterAgentRequest) UnmarshalCbor(r io.Reader) error {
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

	extra, err := readAnyMap(r)
	if err != nil {
		return err
	}

	m.AgentID = agentID
	m.Extra = extra

	return nil
}
