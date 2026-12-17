package daemon

import (
	"errors"
	"io"

	"github.com/dtn7/cboring"
)

// CreateAdapterRequest is a request to create an adapter.
// GatewayRef identifies the gateway the adapter is associated with.
type CreateAdapterRequest struct {
	Name        string
	Description string
	GatewayRef  string
	Config      map[string]any
}

// MarshalCbor encodes the request as a CBOR array:
// [name, description, gatewayRef, config].
func (m *CreateAdapterRequest) MarshalCbor(w io.Writer) error {
	err := cboring.WriteArrayLength(4, w)
	if err != nil {
		return err
	}

	for _, s := range []string{m.Name, m.Description, m.GatewayRef} {
		err := cboring.WriteTextString(s, w)
		if err != nil {
			return err
		}
	}

	return writeAnyMap(m.Config, w)
}

// UnmarshalCbor decodes the request from its CBOR representation.
func (m *CreateAdapterRequest) UnmarshalCbor(r io.Reader) error {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return err
	}
	if l != 4 {
		return errors.New("invalid message array length")
	}

	for _, f := range []*string{&m.Name, &m.Description, &m.GatewayRef} {
		s, err := cboring.ReadTextString(r)
		if err != nil {
			return err
		}
		*f = s
	}

	config, err := readAnyMap(r)
	if err != nil {
		return err
	}
	m.Config = config

	return nil
}
