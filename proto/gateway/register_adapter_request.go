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
	Config    map[string]any
}

// MarshalCbor encodes the request as a CBOR array: [adapterID, config].
func (m *RegisterAdapterRequest) MarshalCbor(w io.Writer) error {
	err := cboring.WriteArrayLength(2, w)
	if err != nil {
		return err
	}

	err = cboring.WriteTextString(m.AdapterID, w)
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
	if l != 2 {
		return errors.New("invalid message array length")
	}

	adapterID, err := cboring.ReadTextString(r)
	if err != nil {
		return err
	}

	config, err := readAnyMap(r)
	if err != nil {
		return err
	}

	m.AdapterID = adapterID
	m.Config = config

	return nil
}
