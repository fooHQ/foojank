package gateway

import (
	"errors"
	"io"

	"github.com/dtn7/cboring"
)

// RegisterAdapterRequest is a request to register an adapter with the gateway.
// Config holds the user-provided part of the adapter configuration.
type RegisterAdapterRequest struct {
	AdapterID string
	Host      string
	Port      int
	Config    map[string]any
}

// MarshalCbor encodes the request as a CBOR array: [adapterID, host, port, config].
func (m *RegisterAdapterRequest) MarshalCbor(w io.Writer) error {
	err := cboring.WriteArrayLength(4, w)
	if err != nil {
		return err
	}

	err = cboring.WriteTextString(m.AdapterID, w)
	if err != nil {
		return err
	}

	err = cboring.WriteTextString(m.Host, w)
	if err != nil {
		return err
	}

	err = cboring.WriteInt(int64(m.Port), w)
	if err != nil {
		return err
	}

	return writeAnyMap(m.Config, w)
}

// UnmarshalCbor decodes the request from its CBOR representation.
func (m *RegisterAdapterRequest) UnmarshalCbor(r io.Reader) error {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return err
	}
	if l != 4 {
		return errors.New("invalid message array length")
	}

	adapterID, err := cboring.ReadTextString(r)
	if err != nil {
		return err
	}

	host, err := cboring.ReadTextString(r)
	if err != nil {
		return err
	}

	port, err := cboring.ReadInt(r)
	if err != nil {
		return err
	}

	config, err := readAnyMap(r)
	if err != nil {
		return err
	}

	m.AdapterID = adapterID
	m.Host = host
	m.Port = int(port)
	m.Config = config

	return nil
}
