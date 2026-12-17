package daemon

import (
	"errors"
	"io"

	"github.com/dtn7/cboring"
)

// ListAdaptersResponse is a response to a ListAdaptersRequest.
type ListAdaptersResponse struct {
	Adapters []Adapter
	Error    error
}

// MarshalCbor encodes the response as a CBOR array: [adapters, error].
func (m *ListAdaptersResponse) MarshalCbor(w io.Writer) error {
	err := cboring.WriteArrayLength(2, w)
	if err != nil {
		return err
	}

	err = writeAdapterSlice(m.Adapters, w)
	if err != nil {
		return err
	}

	return writeError(m.Error, w)
}

// UnmarshalCbor decodes the response from its CBOR representation.
func (m *ListAdaptersResponse) UnmarshalCbor(r io.Reader) error {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return err
	}
	if l != 2 {
		return errors.New("invalid message array length")
	}

	adapters, err := readAdapterSlice(r)
	if err != nil {
		return err
	}
	m.Adapters = adapters

	respErr, err := readError(r)
	if err != nil {
		return err
	}
	m.Error = respErr

	return nil
}
