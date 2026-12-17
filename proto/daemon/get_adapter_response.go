package daemon

import (
	"errors"
	"io"

	"github.com/dtn7/cboring"
)

// GetAdapterResponse is a response to a GetAdapterRequest.
type GetAdapterResponse struct {
	Adapter Adapter
	Error   error
}

// MarshalCbor encodes the response as a CBOR array: [adapter, error].
func (m *GetAdapterResponse) MarshalCbor(w io.Writer) error {
	err := cboring.WriteArrayLength(2, w)
	if err != nil {
		return err
	}

	err = m.Adapter.MarshalCbor(w)
	if err != nil {
		return err
	}

	return writeError(m.Error, w)
}

// UnmarshalCbor decodes the response from its CBOR representation.
func (m *GetAdapterResponse) UnmarshalCbor(r io.Reader) error {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return err
	}
	if l != 2 {
		return errors.New("invalid message array length")
	}

	var adapter Adapter
	err = adapter.UnmarshalCbor(r)
	if err != nil {
		return err
	}
	m.Adapter = adapter

	respErr, err := readError(r)
	if err != nil {
		return err
	}
	m.Error = respErr

	return nil
}
