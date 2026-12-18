package gateway

import (
	"errors"
	"io"

	"github.com/dtn7/cboring"
)

// UnregisterAdapterRequest is a request to unregister an adapter from the gateway.
type UnregisterAdapterRequest struct {
	AdapterID string
}

// MarshalCbor encodes the request as a CBOR array: [adapterID].
func (m *UnregisterAdapterRequest) MarshalCbor(w io.Writer) error {
	err := cboring.WriteArrayLength(1, w)
	if err != nil {
		return err
	}

	return cboring.WriteTextString(m.AdapterID, w)
}

// UnmarshalCbor decodes the request from its CBOR representation.
func (m *UnregisterAdapterRequest) UnmarshalCbor(r io.Reader) error {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return err
	}
	if l != 1 {
		return errors.New("invalid message array length")
	}

	adapterID, err := cboring.ReadTextString(r)
	if err != nil {
		return err
	}
	m.AdapterID = adapterID

	return nil
}
