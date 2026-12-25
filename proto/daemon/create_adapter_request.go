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
	Host        string
	Port        int
	Config      map[string]any
}

// MarshalCbor encodes the request as a CBOR array:
// [name, description, gatewayRef, host, port, config].
func (m *CreateAdapterRequest) MarshalCbor(w io.Writer) error {
	err := cboring.WriteArrayLength(6, w)
	if err != nil {
		return err
	}

	for _, s := range []string{m.Name, m.Description, m.GatewayRef, m.Host} {
		err := cboring.WriteTextString(s, w)
		if err != nil {
			return err
		}
	}

	err = cboring.WriteInt(int64(m.Port), w)
	if err != nil {
		return err
	}

	return writeAnyMap(m.Config, w)
}

// UnmarshalCbor decodes the request from its CBOR representation.
func (m *CreateAdapterRequest) UnmarshalCbor(r io.Reader) error {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return err
	}
	if l != 6 {
		return errors.New("invalid message array length")
	}

	for _, f := range []*string{&m.Name, &m.Description, &m.GatewayRef, &m.Host} {
		s, err := cboring.ReadTextString(r)
		if err != nil {
			return err
		}
		*f = s
	}

	port, err := cboring.ReadInt(r)
	if err != nil {
		return err
	}

	config, err := readAnyMap(r)
	if err != nil {
		return err
	}

	m.Port = int(port)
	m.Config = config

	return nil
}
