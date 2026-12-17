package daemon

import (
	"errors"
	"io"

	"github.com/dtn7/cboring"
)

// GetAdapterRequest is a request to retrieve an adapter.
// AdapterRef identifies the adapter.
type GetAdapterRequest struct {
	AdapterRef string
}

// MarshalCbor encodes the request as a CBOR array: [adapterRef].
func (m *GetAdapterRequest) MarshalCbor(w io.Writer) error {
	err := cboring.WriteArrayLength(1, w)
	if err != nil {
		return err
	}

	return cboring.WriteTextString(m.AdapterRef, w)
}

// UnmarshalCbor decodes the request from its CBOR representation.
func (m *GetAdapterRequest) UnmarshalCbor(r io.Reader) error {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return err
	}
	if l != 1 {
		return errors.New("invalid message array length")
	}

	adapterRef, err := cboring.ReadTextString(r)
	if err != nil {
		return err
	}
	m.AdapterRef = adapterRef

	return nil
}
