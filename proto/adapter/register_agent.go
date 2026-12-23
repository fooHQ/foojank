package adapter

import (
	"errors"
	"io"

	"github.com/dtn7/cboring"
)

// RegisterAgent is a registration notice stored for an adapter.
// The gateway appends one when an agent registers, and replays the stored
// notices when an adapter registers. An adapter reads them with
// GetRegistrations.
type RegisterAgent struct {
	AgentID string
	OS      string
	Arch    string
	Env     map[string]string
}

// MarshalCbor encodes the notice as a CBOR array: [agentID, os, arch, env].
func (m *RegisterAgent) MarshalCbor(w io.Writer) error {
	err := cboring.WriteArrayLength(4, w)
	if err != nil {
		return err
	}

	for _, s := range []string{m.AgentID, m.OS, m.Arch} {
		err := cboring.WriteTextString(s, w)
		if err != nil {
			return err
		}
	}

	return writeStringMap(m.Env, w)
}

// UnmarshalCbor decodes the notice from its CBOR representation.
func (m *RegisterAgent) UnmarshalCbor(r io.Reader) error {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return err
	}
	if l != 4 {
		return errors.New("invalid message array length")
	}

	for _, f := range []*string{&m.AgentID, &m.OS, &m.Arch} {
		s, err := cboring.ReadTextString(r)
		if err != nil {
			return err
		}
		*f = s
	}

	env, err := readStringMap(r)
	if err != nil {
		return err
	}
	m.Env = env

	return nil
}
